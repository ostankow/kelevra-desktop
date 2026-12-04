package sluzhba

import (
	"encoding/json"
	"github.com/HRYNdev/kelevra-desktop/internal/hranenie"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouteSettingsPersistenceAndInvalidPaths(t *testing.T) {
	s := sluzhbaDlyaProverki(t)
	body := `{"vyborochnoe":false,"napryamuyu":["C:\\Program Files\\Bank\\client.exe","c:\\program files\\bank\\CLIENT.exe"]}`
	w := httptest.NewRecorder()
	s.marshrutRuchka(w, httptest.NewRequest(http.MethodPost, "/api/marshrut", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	n, err := hranenie.Zagruzit()
	if err != nil {
		t.Fatal(err)
	}
	if !n.PolnyyVPN || len(n.PryamyePrilozheniya) != 1 {
		t.Fatal("settings not persisted/deduplicated")
	}
	for _, bad := range []string{`client.exe`, `C:\test.txt`, `C:\bad.exe` + "\n" + `C:\evil.exe`} {
		payload, _ := json.Marshal(marshrutNastroyki{Vyborochnoe: true, Napryamuyu: []string{bad}})
		w := httptest.NewRecorder()
		s.marshrutRuchka(w, httptest.NewRequest(http.MethodPost, "/api/marshrut", strings.NewReader(string(payload))))
		if w.Code == 200 {
			t.Fatalf("unsafe path accepted %q", bad)
		}
	}
	if !s.Nastroyki.PolnyyVPN {
		t.Fatal("invalid request changed settings")
	}
}
