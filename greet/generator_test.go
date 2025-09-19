package greet

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// update флаг для обновления golden-файлов.
var update = os.Getenv("UPDATE_GOLDEN") != ""

func TestHello(t *testing.T) {
	cases := []struct {
		name string
		lang string
	}{
		{"Alex", "en"},
		{"Алексей", "ru"},
		{"Carlos", "es"},
	}

	for _, tc := range cases {
		t.Run(tc.name+"_"+tc.lang, func(t *testing.T) {
			service := NewGreetingService(tc.lang)
			result := service.Hello(tc.name)

			// Путь к golden файлу
			goldenFile := filepath.Join("testdata", "golden", "hello_"+tc.lang+".golden")

			if update {
				err := os.WriteFile(goldenFile, []byte(result), 0644)
				if err != nil {
					t.Fatalf("Failed to update golden file: %v", err)
				}
				t.Logf("Updated golden file: %s", goldenFile)
				return
			}

			// Чтение ожидаемого результата из golden файла
			expected, err := os.ReadFile(goldenFile)
			if err != nil {
				t.Fatalf("Failed to read golden file: %v", err)
			}

			if diff := cmp.Diff(string(expected), result); diff != "" {
				t.Errorf("Hello() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
