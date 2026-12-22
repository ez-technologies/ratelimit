package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ez-technologies/ratelimit"
	"github.com/stretchr/testify/assert"
)

func TestLoginWithEmptyRemoteAddrIsRefusedBeforeAllow(t *testing.T) {
	limits := ratelimit.New(time.Minute)
	mux := newMux(limits)
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = ""
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, 0, limits.Len(), "Allow must not run, so no bucket is created")
}
