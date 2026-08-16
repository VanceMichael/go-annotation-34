// Package httpapi 暴露赛程、成绩与判分的查询接口。
//
// 接口默认不带鉴权，仅面向内网或本地演练环境。若需暴露到公网，
// 必须在前置网关补充身份认证与访问控制。
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"roboarena/internal/model"
	"roboarena/internal/report"
	"roboarena/internal/roster"
	"roboarena/internal/scene"
	"roboarena/internal/score"
	"roboarena/internal/seed"
)

// Server 持有赛程与成绩台账。
type Server struct {
	roster *roster.Registry
	events *scene.Registry
}

// New 构造 HTTP 服务。
func New() (*Server, error) {
	r := roster.NewRegistry()
	if err := r.AddTeams(seed.Teams()); err != nil {
		return nil, err
	}
	if err := r.AddRobots(seed.Robots()); err != nil {
		return nil, err
	}
	reg := scene.NewRegistry()
	if err := reg.AddAll(seed.Events()); err != nil {
		return nil, err
	}
	return &Server{roster: r, events: reg}, nil
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, model.ErrTeamNotFound),
		errors.Is(err, model.ErrRobotNotFound),
		errors.Is(err, model.ErrEventNotFound):
		return http.StatusNotFound
	case errors.Is(err, model.ErrClassMismatch),
		errors.Is(err, model.ErrRunRejected):
		return http.StatusConflict
	case errors.Is(err, model.ErrRubricMissing),
		errors.Is(err, model.ErrRubricInvalid),
		errors.Is(err, model.ErrScoreMismatch),
		errors.Is(err, model.ErrRankUnstable):
		return http.StatusUnprocessableEntity
	case errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled),
		errors.Is(err, model.ErrJudgeChannelThrottled):
		return http.StatusServiceUnavailable
	case errors.Is(err, model.ErrJudgeChannelUnavailable):
		return http.StatusBadGateway
	case errors.Is(err, model.ErrUnknownDiscipline),
		errors.Is(err, model.ErrUnknownRobotClass),
		errors.Is(err, model.ErrUnknownCriterion),
		errors.Is(err, model.ErrInvalidTeam),
		errors.Is(err, model.ErrInvalidRobot),
		errors.Is(err, model.ErrInvalidEvent),
		errors.Is(err, model.ErrInvalidRun):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func codeFor(err error) string {
	switch {
	case errors.Is(err, model.ErrEventNotFound):
		return "event_not_found"
	case errors.Is(err, model.ErrTeamNotFound):
		return "team_not_found"
	case errors.Is(err, model.ErrRobotNotFound):
		return "robot_not_found"
	case errors.Is(err, model.ErrRubricMissing):
		return "rubric_missing"
	case errors.Is(err, model.ErrRubricInvalid):
		return "rubric_invalid"
	case errors.Is(err, model.ErrScoreMismatch):
		return "score_mismatch"
	case errors.Is(err, model.ErrClassMismatch):
		return "class_mismatch"
	default:
		return "internal_error"
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	writeJSON(w, statusFor(err), map[string]any{
		"error": map[string]string{"code": codeFor(err), "message": err.Error()},
	})
}

// Handler 返回装配好的路由。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/teams", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"teams": s.roster.Teams()})
	})

	mux.HandleFunc("/api/robots", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"robots": s.roster.Robots()})
	})

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"events":        s.events.List(),
			"scored_events": s.events.ScoredEvents(),
		})
	})

	mux.HandleFunc("/api/events/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/events/")
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		id := parts[0]
		if id == "" {
			writeErr(w, fmt.Errorf("%w: 缺少赛项编号", model.ErrInvalidEvent))
			return
		}
		ev, err := s.events.Get(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		if len(parts) == 1 {
			writeJSON(w, http.StatusOK, map[string]any{"event": ev, "scored": ev.Scored()})
			return
		}
		switch parts[1] {
		case "score":
			t, cerr := score.Compute(ev, seed.Runs())
			if cerr != nil {
				writeErr(w, cerr)
				return
			}
			if len(t.Skipped) > 0 {
				writeErr(w, fmt.Errorf("%w: 赛项 %s 无法按维度计分", model.ErrRubricMissing, ev.ID))
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"event_id": ev.ID, "results": t.Results, "best": t.Best,
			})
		case "rank":
			t, cerr := score.Compute(ev, seed.Runs())
			if cerr != nil {
				writeErr(w, cerr)
				return
			}
			if len(t.Skipped) > 0 {
				writeErr(w, fmt.Errorf("%w: 赛项 %s 无法按维度计分", model.ErrRubricMissing, ev.ID))
				return
			}
			standings := score.Rank(t, seed.RobotTeam())
			if verr := score.Verify(t, standings); verr != nil {
				writeErr(w, verr)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"event_id": ev.ID, "standings": standings,
			})
		default:
			writeErr(w, fmt.Errorf("%w: 未知子资源 %q", model.ErrInvalidEvent, parts[1]))
		}
	})

	mux.HandleFunc("/api/report/schedule", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"rows": report.Schedule(s.events)})
	})

	mux.HandleFunc("/api/report/scale", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"summary": report.Scale(s.roster, s.events)})
	})

	mux.HandleFunc("/api/report/medals", func(w http.ResponseWriter, r *http.Request) {
		tallies, skipped, err := score.ComputeAll(s.events.List(), seed.Runs())
		if err != nil {
			writeErr(w, err)
			return
		}
		all := make([]score.Standing, 0, 16)
		for _, t := range tallies {
			all = append(all, score.Rank(t, seed.RobotTeam())...)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"rows": report.Medals(s.roster, all), "skipped": len(skipped),
		})
	})

	return mux
}
