package notes_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/MatveySotnikov/Go_Mongo/internal/db"
	"github.com/MatveySotnikov/Go_Mongo/internal/notes"
	"go.mongodb.org/mongo-driver/mongo"
)

func getMongoURI(_ *testing.T) string {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return "mongodb://root:secret@localhost:27017/?authSource=admin"
	}
	return uri
}

func TestNotesRepo(t *testing.T) {
	ctx := context.Background()
	uri := getMongoURI(t)
	testDBName := "pz8_test_" + time.Now().Format("20060102150405")

	deps, err := db.ConnectMongo(ctx, uri, testDBName)
	if err != nil {
		t.Skipf("Не удалось подключиться к MongoDB для тестирования. Пропуск теста: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := deps.Database.Drop(cleanupCtx); err != nil {
			t.Logf("Предупреждение: не удалось удалить тестовую БД %s: %v", testDBName, err)
		}

		if err := deps.Client.Disconnect(cleanupCtx); err != nil {
			t.Logf("Предупреждение: не удалось отключить MongoDB клиент: %v", err)
		}
	})

	r, err := notes.NewRepo(deps.Database)
	if err != nil {
		t.Fatalf("Не удалось инициализировать репозиторий: %v", err)
	}

	t.Run("CreateAndByID_Success", func(t *testing.T) {
		const title = "Уникальный заголовок 1"
		const content = "Содержание тестовой заметки"

		created, err := r.Create(ctx, title, content)
		if err != nil {
			t.Fatalf("Create вернул ошибку: %v", err)
		}
		if created.ID.IsZero() {
			t.Fatal("Созданная заметка не имеет ID")
		}

		got, err := r.ByID(ctx, created.ID.Hex())
		if err != nil {
			t.Fatalf("ByID вернул ошибку: %v", err)
		}

		if got.Title != title {
			t.Errorf("Заголовок не совпадает: ожидалось %q, получено %q", title, got.Title)
		}
		if got.Content != content {
			t.Errorf("Содержание не совпадает: ожидалось %q, получено %q", content, got.Content)
		}
	})

	t.Run("ByID_NotFound", func(t *testing.T) {
		nonExistentID := "000000000000000000000001"

		_, err := r.ByID(ctx, nonExistentID)

		if !errors.Is(err, notes.ErrNotFound) {
			t.Fatalf("Ожидалась ошибка ErrNotFound, получено %v", err)
		}
	})

	t.Run("ByID_InvalidID", func(t *testing.T) {
		invalidID := "not-a-hex"

		_, err := r.ByID(ctx, invalidID)

		if !errors.Is(err, notes.ErrNotFound) {
			t.Fatalf("Ожидалась ошибка ErrNotFound для невалидного ID, получено %v", err)
		}
	})

	t.Run("Create_DuplicateTitleFails", func(t *testing.T) {
		const uniqueTitle = "Заголовок, который должен быть уникальным"

		_, err := r.Create(ctx, uniqueTitle, "Контент 1")
		if err != nil {
			t.Fatalf("Первый Create вернул ошибку: %v", err)
		}

		_, err = r.Create(ctx, uniqueTitle, "Контент 2")

		var writeException mongo.WriteException
		if errors.As(err, &writeException) {
			if len(writeException.WriteErrors) > 0 && writeException.WriteErrors[0].Code == 11000 {
				return
			}
		}

		t.Fatalf("Ожидалась ошибка нарушения уникального индекса (код 11000), получено %v", err)
	})
}
