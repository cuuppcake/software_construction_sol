package analyze_test

import (
	"archive/zip"
	"bytes"
	"testing"
	"vyshbuild/internal/analyze"
)

func archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, text := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCheck(t *testing.T) {
	main := "package main\nfunc main(){}"
	cases := []struct {
		name string
		file string
		data []byte
		ok   bool
	}{
		{"одиночный файл", "app.go", []byte(main), true},
		{"синтаксическая ошибка", "app.go", []byte("package #"), false},
		{"аргумент main", "app.go", []byte("package main\nfunc main(x int){}"), false},
		{"модуль в подпапке", "project.zip", archive(t, map[string]string{"project/go.mod": "module example", "project/cmd/run/main.go": main}), true},
		{"точка входа вне модуля", "project.zip", archive(t, map[string]string{"project/go.mod": "module example", "main.go": main}), false},
		{"только README", "project.zip", archive(t, map[string]string{"README.md": "пример"}), false},
		{"повреждённый архив", "project.zip", []byte("zip"), false},
		{"пустой файл", "app.go", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, why := analyze.Check(c.file, c.data)
			if ok != c.ok || why == "" {
				t.Fatalf("результат проверки %t, ожидался %t, причина %q", ok, c.ok, why)
			}
		})
	}
}
