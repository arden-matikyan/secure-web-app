package tests

import (
	"strings"
	"testing"

	"net/http/httptest"
)

func TestStartSession(t *testing.T) {
	app := setupFiberApp()
	cookie := loginTestUser(t, app)

	// First: create a workout template for this user
	createReq := httptest.NewRequest("POST", "/api/workouts",
		strings.NewReader(`{
            "name":"TestWorkout",
            "exercises":[{"exerciseID":1,"sets":3,"reps":"10","weight":20,"restTime":60}]
        }`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Add("Cookie", cookie)
	createResp, _ := app.Test(createReq)
	if createResp.StatusCode != 200 {
		t.Fatalf("expected workout create 200, got %d", createResp.StatusCode)
	}

	// Now: start a session using the newly created workout template (ID=1)
	startReq := httptest.NewRequest("POST", "/api/sessions/start",
		strings.NewReader(`{"workoutTemplateID":1}`))
	startReq.Header.Set("Content-Type", "application/json")
	startReq.Header.Add("Cookie", cookie)

	startResp, _ := app.Test(startReq)
	if startResp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", startResp.StatusCode)
	}
}

func TestSessionRequiresAuth(t *testing.T) {
	app := setupFiberApp()

	req := httptest.NewRequest("GET", "/api/sessions", nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
