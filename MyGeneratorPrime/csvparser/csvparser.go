package csvparser

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

type Row struct {
	Name  string
	Prime string
	Img   string
}

func Parse(path string) ([]Row, error) {
	if path == "" {
		return nil, errors.New("chemin vide")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	var out []Row
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := split(line)
		if len(parts) < 3 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		prime := strings.TrimSpace(parts[1])
		img := strings.Trim(parts[2], "\" ")
		out = append(out, Row{Name: name, Prime: prime, Img: img})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func split(s string) []string {
	var res []string
	var cur strings.Builder
	q := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			q = !q
			continue
		}
		if c == ';' && !q {
			res = append(res, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	res = append(res, cur.String())
	return res
}
