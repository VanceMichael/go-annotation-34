package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"roboarena/internal/httpapi"
	"roboarena/internal/seed"
)

func newServer(t *testing.T) http.Handler {
	t.Helper()
	s, err := httpapi.New()
	if err != nil {
		t.Fatalf("构造服务失败: %v", err)
	}
	return s.Handler()
}

func get(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	payload := map[string]any{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("响应不是合法 JSON: %v\n%s", err, rec.Body.String())
		}
	}
	return rec.Code, payload
}

func TestHealthz(t *testing.T) {
	code, payload := get(t, newServer(t), "/healthz")
	if code != http.StatusOK || payload["ok"] != true {
		t.Fatalf("健康检查异常: %d %v", code, payload)
	}
}

func TestListEndpoints(t *testing.T) {
	h := newServer(t)
	for _, p := range []string{"/api/teams", "/api/robots", "/api/events"} {
		if code, payload := get(t, h, p); code != http.StatusOK || len(payload) == 0 {
			t.Fatalf("%s 异常: %d %v", p, code, payload)
		}
	}
}

func TestEventScoreForScoredEvent(t *testing.T) {
	code, payload := get(t, newServer(t), "/api/events/E-SCENE-A/score")
	if code != http.StatusOK {
		t.Fatalf("计分赛项应返回 200, 实际 %d %v", code, payload)
	}
	if payload["results"] == nil {
		t.Fatalf("缺少计分结果: %v", payload)
	}
}

func TestEventScoreForUnscoredEventIsUnprocessable(t *testing.T) {
	h := newServer(t)
	for _, id := range seed.UnscoredEventIDs() {
		code, payload := get(t, h, "/api/events/"+id+"/score")
		if code != http.StatusUnprocessableEntity {
			t.Fatalf("赛项 %s 未配置细则应返回 422, 实际 %d %v", id, code, payload)
		}
	}
}

func TestEventRankForScoredEvent(t *testing.T) {
	code, payload := get(t, newServer(t), "/api/events/E-SCENE-B/rank")
	if code != http.StatusOK || payload["standings"] == nil {
		t.Fatalf("排名接口异常: %d %v", code, payload)
	}
}

func TestEventNotFound(t *testing.T) {
	code, _ := get(t, newServer(t), "/api/events/E-NOPE")
	if code != http.StatusNotFound {
		t.Fatalf("不存在的赛项应返回 404, 实际 %d", code)
	}
}

func TestReportEndpoints(t *testing.T) {
	h := newServer(t)
	if code, payload := get(t, h, "/api/report/schedule"); code != http.StatusOK || payload["rows"] == nil {
		t.Fatalf("赛程报表异常: %d %v", code, payload)
	}
	if code, payload := get(t, h, "/api/report/scale"); code != http.StatusOK || payload["summary"] == nil {
		t.Fatalf("规模报表异常: %d %v", code, payload)
	}
	code, payload := get(t, h, "/api/report/medals")
	if code != http.StatusOK || payload["rows"] == nil {
		t.Fatalf("奖牌榜异常: %d %v", code, payload)
	}
	if payload["skipped"] != float64(len(seed.UnscoredEventIDs())) {
		t.Fatalf("跳过赛项数应为 %d, 实际 %v", len(seed.UnscoredEventIDs()), payload["skipped"])
	}
}
