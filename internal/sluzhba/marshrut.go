package sluzhba

import (
	"encoding/json"
	"fmt"
	"github.com/HRYNdev/kelevra-desktop/internal/hranenie"
	"github.com/HRYNdev/kelevra-desktop/internal/prilozheniya"
	"net/http"
	"regexp"
	"strings"
)

type marshrutNastroyki struct {
	Vyborochnoe bool                     `json:"vyborochnoe"`
	Napryamuyu  []string                 `json:"napryamuyu"`
	Programmy   []prilozheniya.Programma `json:"programmy"`
}

var windowsExe = regexp.MustCompile(`(?i)^(?:[a-z]:\\|\\\\[^\\]+\\[^\\]+\\).+\.exe$`)

func proveritPuti(paths []string) ([]string, error) {
	if len(paths) > 64 {
		return nil, fmt.Errorf("Не больше 64 программ")
	}
	result := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, p := range paths {
		p = strings.ReplaceAll(strings.Trim(strings.TrimSpace(p), "\""), "/", `\`)
		if len(p) > 1024 || strings.ContainsAny(p, "\x00\r\n") || !windowsExe.MatchString(p) {
			return nil, fmt.Errorf("Укажите полный путь к файлу .exe, например C:\\Program Files\\Программа\\app.exe")
		}
		key := strings.ToLower(p)
		if !seen[key] {
			seen[key] = true
			result = append(result, p)
		}
	}
	return result, nil
}
func (s *Sluzhba) marshrutRuchka(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodPost {
		var input marshrutNastroyki
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 70000)).Decode(&input); err != nil {
			otdat(w, nil, err)
			return
		}
		paths, err := proveritPuti(input.Napryamuyu)
		if err != nil {
			otdat(w, nil, err)
			return
		}
		s.zamok.Lock()
		s.marshrutZamok.Lock()
		oldFull, oldPaths := s.Nastroyki.PolnyyVPN, s.Nastroyki.PryamyePrilozheniya
		s.Nastroyki.PolnyyVPN = !input.Vyborochnoe
		s.Nastroyki.PryamyePrilozheniya = paths
		err = hranenie.Sohranit(s.Nastroyki)
		if err != nil {
			s.Nastroyki.PolnyyVPN = oldFull
			s.Nastroyki.PryamyePrilozheniya = oldPaths
		}
		s.marshrutZamok.Unlock()
		s.zamok.Unlock()
		if err != nil {
			otdat(w, nil, err)
			return
		}
	}
	s.zamok.Lock()
	result := marshrutNastroyki{Vyborochnoe: !s.Nastroyki.PolnyyVPN, Napryamuyu: append([]string{}, s.Nastroyki.PryamyePrilozheniya...)}
	s.zamok.Unlock()
	result.Programmy = prilozheniya.Spisok()
	otdat(w, result, nil)
}
