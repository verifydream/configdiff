package diff

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestIdenticalYAML(t *testing.T) {
	dir := t.TempDir()
	content := `services:
  web:
    image: nginx:1.25
    ports:
      - "8080:80"`
	f1 := writeFile(t, dir, "a.yaml", content)
	f2 := writeFile(t, dir, "b.yaml", content)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 changes, got %d", len(results))
	}
}

func TestImageTagChange(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  web:
    image: nginx:1.25`
	b := `services:
  web:
    image: nginx:1.26`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
	c := results[0]
	if c.Severity != Moderate {
		t.Errorf("expected moderate severity, got %s", c.Severity)
	}
	if c.Type != Modified {
		t.Errorf("expected modified, got %s", c.Type)
	}
}

func TestVolumeRemoved(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  db:
    image: postgres:16
    volumes:
      - pgdata:/var/lib/postgresql/data`
	b := `services:
  db:
    image: postgres:16`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
	if results[0].Severity != Breaking {
		t.Errorf("expected breaking severity for removed volume, got %s", results[0].Severity)
	}
}

func TestPortAdded(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  web:
    image: nginx:1.25`
	b := `services:
  web:
    image: nginx:1.25
    ports:
      - "443:443"`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
	if results[0].Severity != Moderate {
		t.Errorf("expected moderate for added ports, got %s", results[0].Severity)
	}
}

func TestPrivilegedAdded(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  app:
    image: myapp:v1`
	b := `services:
  app:
    image: myapp:v1
    privileged: true`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
	if results[0].Severity != Breaking {
		t.Errorf("expected breaking for privileged, got %s", results[0].Severity)
	}
}

func TestJSONComparison(t *testing.T) {
	dir := t.TempDir()
	a := `{"services": {"web": {"image": "nginx:1.25"}}}`
	b := `{"services": {"web": {"image": "nginx:1.26"}}}`
	f1 := writeFile(t, dir, "a.json", a)
	f2 := writeFile(t, dir, "b.json", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
}

func TestEnvChange(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  app:
    environment:
      DATABASE_URL: postgres://db:5432/app`
	b := `services:
  app:
    environment:
      DATABASE_URL: postgres://db:5432/app_new`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 change, got %d", len(results))
	}
	if results[0].Severity != Moderate {
		t.Errorf("expected moderate for env change, got %s", results[0].Severity)
	}
}

func TestMissingFile(t *testing.T) {
	dir := t.TempDir()
	f1 := writeFile(t, dir, "a.yaml", `{"a": 1}`)
	_, err := Compare(f1, "/nonexistent/file.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestJSONMissingFile(t *testing.T) {
	_, err := Compare("/no/such/file.json", "/also/missing.json")
	if err == nil {
		t.Error("expected error for missing files")
	}
}

func TestIdenticalJSON(t *testing.T) {
	dir := t.TempDir()
	a := `{"services": {"web": {"image": "nginx:1.25", "ports": ["8080:80"]}}}`
	b := `{"services": {"web": {"image": "nginx:1.25", "ports": ["8080:80"]}}}`
	f1 := writeFile(t, dir, "a.json", a)
	f2 := writeFile(t, dir, "b.json", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 changes, got %d", len(results))
	}
}

func TestAddAndRemoveKeys(t *testing.T) {
	dir := t.TempDir()
	a := `services:
  web:
    image: nginx:1.25
    ports:
      - "8080:80"`
	b := `services:
  web:
    image: nginx:1.25
    volumes:
      - data:/app/data`
	f1 := writeFile(t, dir, "a.yaml", a)
	f2 := writeFile(t, dir, "b.yaml", b)

	results, err := Compare(f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 {
		t.Fatalf("expected >=2 changes (port removed + volume added), got %d", len(results))
	}
}

func TestSeverityIcons(t *testing.T) {
	if Safe.Icon() != "🟢" || Moderate.Icon() != "🟡" || Breaking.Icon() != "🔴" {
		t.Error("unexpected severity icons")
	}
}

func TestSeverityStringer(t *testing.T) {
	if Safe.String() != "safe" || Moderate.String() != "moderate" || Breaking.String() != "breaking" {
		t.Error("unexpected severity strings")
	}
}

func TestUnknownSeverityString(t *testing.T) {
	s := Severity(99)
	if s.String() != "unknown" {
		t.Errorf("got %q for unknown severity", s.String())
	}
}

func TestChangeTypeSymbols(t *testing.T) {
	if Added.Symbol() != "+" || Removed.Symbol() != "-" || Modified.Symbol() != "~" {
		t.Error("unexpected change type symbols")
	}
}

func TestChangeFormat(t *testing.T) {
	c := Change{
		Path:     "services.web.image",
		Type:     Modified,
		Severity: Moderate,
		OldValue: "nginx:1.25",
		NewValue: "nginx:1.26",
	}
	out := c.FormatTerminal()
	if out == "" {
		t.Error("FormatTerminal returned empty string")
	}
}
