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
