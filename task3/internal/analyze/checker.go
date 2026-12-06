package analyze

import (
	"archive/zip"
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"path"
	"strings"
)

func Check(name string, data []byte) (bool, string) {
	if len(data) == 0 {
		return false, "файл пуст"
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".go":
		main, err := hasMain(name, data)
		if err != nil {
			return false, "синтаксическая ошибка в исходнике Go"
		}
		if main {
			return true, "найдена точка входа main"
		}
		return false, "в исходнике нет точки входа main"
	case ".zip":
		return checkArchive(data)
	default:
		return false, "поддерживаются файлы .go и .zip"
	}
}

func hasMain(name string, data []byte) (bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), name, data, parser.SkipObjectResolution)
	if err != nil || file.Name.Name != "main" {
		return false, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "main" || fn.Recv != nil || fn.Body == nil {
			continue
		}
		signature := fn.Type
		if signature.TypeParams == nil && signature.Params.NumFields() == 0 && signature.Results.NumFields() == 0 {
			return true, nil
		}
	}
	return false, nil
}

func checkArchive(data []byte) (bool, string) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, "не удалось прочитать ZIP"
	}
	if len(archive.File) > 1024 {
		return false, "в архиве больше 1024 записей"
	}
	modules := map[string]bool{}
	for _, f := range archive.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !fs.ValidPath(f.Name) || strings.Contains(f.Name, "\\") {
			return false, "некорректный путь в архиве"
		}
		if path.Base(f.Name) == "go.mod" {
			modules[path.Dir(f.Name)] = true
		}
	}
	if len(modules) == 0 {
		return false, "в архиве нет go.mod"
	}
	remaining := int64(16 << 20)
	found := false
	for _, f := range archive.File {
		if f.FileInfo().IsDir() || !strings.HasSuffix(f.Name, ".go") || strings.HasSuffix(f.Name, "_test.go") || !inModule(path.Dir(f.Name), modules) {
			continue
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return false, "исходники в архиве превышают 16 МиБ"
		}
		reader, err := f.Open()
		if err != nil {
			return false, "не удалось открыть исходник в ZIP"
		}
		source, err := io.ReadAll(io.LimitReader(reader, remaining+1))
		reader.Close()
		remaining -= int64(len(source))
		if err != nil || remaining < 0 {
			return false, "не удалось прочитать исходники в пределах лимита"
		}
		main, err := hasMain(f.Name, source)
		if err != nil {
			return false, "синтаксическая ошибка в " + f.Name
		}
		found = found || main
	}
	if found {
		return true, "найдены go.mod и точка входа main"
	}
	return false, "в модуле нет точки входа main"
}

func inModule(dir string, modules map[string]bool) bool {
	for dir != "." && !modules[dir] {
		dir = path.Dir(dir)
	}
	return modules[dir]
}
