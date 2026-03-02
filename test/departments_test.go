package test

import (
	"testing"

	"org-structure-api/internal/http/render"

	"net/http/httptest"

	"github.com/stretchr/testify/require"
)

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	render.JSON(w, 200, map[string]any{"ok": true})
	require.Equal(t, 200, w.Code)
	require.Contains(t, w.Body.String(), `"ok"`)
}
