package cloudinittest

import (
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Der Master-Schlüssel gehört in ein eigenes Volume, nicht neben die Datenbank
// (JanuaPort/januaport#2193).
func TestSchluesselLiegtImEigenenVolume(t *testing.T) {
	for name, compose := range map[string]string{
		"compose": liesDatei(t, "../../compose/docker-compose.yml"),
		"aws":     composeAusCloudInit(t, "../../aws/cloud-init.yaml"),
		"azure":   composeAusCloudInit(t, "../../azure/cloud-init.yaml"),
	} {
		t.Run(name, func(t *testing.T) {
			if fehler := schluesselvolumeFehler(t, compose); len(fehler) != 0 {
				t.Fatal(strings.Join(fehler, "; "))
			}
		})
		for _, zeile := range []string{"JNPT_MASTER_KEY_DIR: /schluessel", "- jnpt-schluessel:/schluessel", "\n  jnpt-schluessel:"} {
			t.Run(name+"/ohne "+strings.TrimSpace(zeile), func(t *testing.T) {
				if !strings.Contains(compose, zeile) {
					t.Fatal("Zeile nicht gefunden")
				}
				if len(schluesselvolumeFehler(t, strings.Replace(compose, zeile, "", 1))) == 0 {
					t.Fatal("fehlende Zeile nicht erkannt")
				}
			})
		}
	}
}

func schluesselvolumeFehler(t *testing.T, compose string) []string {
	t.Helper()
	var datei struct {
		Services map[string]struct {
			Environment map[string]string
			Volumes     []string
		}
		Volumes map[string]any
	}
	if err := yaml.Unmarshal([]byte(compose), &datei); err != nil {
		return []string{err.Error()}
	}
	dienst := datei.Services["jnpt"]
	var fehler []string
	if dienst.Environment["JNPT_MASTER_KEY_DIR"] != "/schluessel" {
		fehler = append(fehler, "JNPT_MASTER_KEY_DIR fehlt")
	}
	if !slices.Contains(dienst.Volumes, "jnpt-schluessel:/schluessel") {
		fehler = append(fehler, "Volume nicht eingehängt")
	}
	if _, da := datei.Volumes["jnpt-schluessel"]; !da {
		fehler = append(fehler, "Volume nicht angelegt")
	}
	return fehler
}

func composeAusCloudInit(t *testing.T, pfad string) string {
	t.Helper()
	var cfg struct {
		Files []struct{ Path, Content string } `yaml:"write_files"`
	}
	if err := yaml.Unmarshal([]byte(liesDatei(t, pfad)), &cfg); err != nil {
		t.Fatal(err)
	}
	for _, datei := range cfg.Files {
		if datei.Path == "/opt/jnpt/docker-compose.yml" {
			return datei.Content
		}
	}
	t.Fatalf("%s: docker-compose.yml nicht gefunden", pfad)
	return ""
}

func liesDatei(t *testing.T, pfad string) string {
	t.Helper()
	b, err := os.ReadFile(pfad)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
