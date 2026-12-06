package feature_test

import (
	"bytes"
	"mime/multipart"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTrainerPhotoCanBeCreatedReplacedAndRemoved(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public", "local"), laraveltest.Env(map[string]string{"FILESYSTEM_DISK": "local"}))
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	staff := client.ActingAs(&admin)
	staff.Upload("/trainers", url.Values{
		"id": {"trainer-photo"}, "name": {"Carlos Silva"}, "email": {"carlos@example.com"},
	}, webtest.FakeImage("photo", "portrait.jpg", 320, 320)).AssertRedirect("/trainers")
	trainer, err := model.Find[models.Trainer](client.Context(), "trainer-photo")
	if err != nil {
		t.Fatal(err)
	}
	if trainer.PhotoPath == nil {
		t.Fatal("trainer photo was not saved")
	}
	firstPath := *trainer.PhotoPath
	if !strings.HasPrefix(firstPath, "trainers/photos/") || !strings.HasSuffix(firstPath, ".png") || strings.HasSuffix(firstPath, "portrait.jpg") {
		t.Fatalf("expected a random filename with its detected extension, got %s", firstPath)
	}
	client.Disk("public").AssertExists(firstPath)
	client.Disk("local").AssertMissing(firstPath)
	photoURL, err := storage.Use("public").URL(client.Context(), firstPath)
	if err != nil {
		t.Fatal(err)
	}
	staff.GetJSON("/trainers/trainer-photo").AssertOK().AssertJSONPath("photo_url", photoURL).AssertJSONMissingPath("photo_path")
	staff.Get("/trainers").AssertOK().AssertProp("trainers.0.photo_url", photoURL)
	staff.Get("/trainers/trainer-photo/edit").AssertOK().AssertProp("trainer.photo_url", photoURL)
	staff.Get("/trainers/trainer-photo/schedule/2099-01-01").AssertOK().AssertProp("trainer.photo_url", photoURL)
	client.Get("/storage/"+firstPath).AssertOK().AssertHeaderContains("Content-Type", "image/png")

	staff.PutJSON("/trainers/trainer-photo", map[string]any{"name": trainer.Name, "email": trainer.Email, "phone": "11999999999"}).AssertOK().AssertJSONPath("photo_url", photoURL)
	client.Disk("public").AssertExists(firstPath)

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for key, value := range map[string]string{"name": trainer.Name, "email": trainer.Email} {
		if err := form.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	photo := webtest.FakeImage("photo", "replacement.png", 200, 200)
	part, err := form.CreateFormFile(photo.Field, photo.Name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(photo.Content); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	staff.PutBody("/trainers/trainer-photo", form.FormDataContentType(), body.Bytes()).AssertRedirect("/trainers")
	trainer, err = model.Find[models.Trainer](client.Context(), trainer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if trainer.PhotoPath == nil || *trainer.PhotoPath == firstPath {
		t.Fatal("replacement photo was not saved")
	}
	secondPath := *trainer.PhotoPath
	client.Disk("public").AssertExists(secondPath).AssertMissing(firstPath)

	staff.PutJSON("/trainers/trainer-photo", map[string]any{"name": trainer.Name, "email": trainer.Email, "remove_photo": true}).AssertOK().AssertJSONPath("photo_url", nil)
	client.AssertDatabaseHas("trainers", db.Values{"id": trainer.ID, "photo_path": nil})
	client.Disk("public").AssertMissing(secondPath)
}

func TestInvalidTrainerPhotosPreserveTheExistingPhoto(t *testing.T) {
	oversized := webtest.FakeImage("photo", "large.png", 20, 20)
	oversized.Content = append(oversized.Content, make([]byte, 2*1024*1024)...)
	for _, test := range []struct {
		name  string
		photo webtest.File
	}{
		{"disguised SVG", webtest.File{Field: "photo", Name: "portrait.png", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}},
		{"non-image", webtest.File{Field: "photo", Name: "portrait.jpg", Content: []byte("not an image")}},
		{"too large", oversized},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := tests.New(t, laraveltest.FakeDisk("public"))
			admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
			trainer := client.Create(factories.Trainer, func(trainer *models.Trainer) { trainer.PhotoPath = new("trainers/photos/existing.png") })
			if err := storage.Use("public").Put(client.Context(), *trainer.PhotoPath, webtest.FakeImage("photo", "existing.png", 20, 20).Content); err != nil {
				t.Fatal(err)
			}
			client.ActingAs(&admin).From("/trainers/"+trainer.ID+"/edit").Upload("/trainers/"+trainer.ID, url.Values{
				"_method": {"PUT"}, "name": {"Changed name"}, "email": {trainer.Email},
			}, test.photo).AssertRedirectBackWithErrors("photo")
			client.AssertDatabaseHas("trainers", db.Values{"id": trainer.ID, "name": trainer.Name, "photo_path": *trainer.PhotoPath})
			client.Disk("public").AssertExists(*trainer.PhotoPath)
		})
	}
}

func TestFailedTrainerCreationCleansUpTheUploadedPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	trainer := client.Create(factories.Trainer)
	client.ActingAs(&admin).From("/trainers/create").Upload("/trainers", url.Values{
		"id": {trainer.ID}, "name": {"Duplicate ID"}, "email": {"unique@example.com"},
	}, webtest.FakeImage("photo", "portrait.png", 20, 20)).AssertRedirectBackWithErrors("email")
	for path, err := range storage.Use("public").AllFiles(client.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		t.Errorf("failed creation left an orphan photo: %s", path)
	}
	client.AssertDatabaseHas("trainers", db.Values{"id": trainer.ID, "name": trainer.Name, "photo_path": nil})
}

func TestOnlyAdministratorsCanUploadTrainerPhotos(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	trainer := client.Create(factories.Trainer)
	user := client.Create(factories.User)
	fields := url.Values{"_method": {"PUT"}, "name": {trainer.Name}, "email": {trainer.Email}}
	client.Upload("/trainers", url.Values{"name": {trainer.Name}, "email": {trainer.Email}}, webtest.FakeImage("photo", "portrait.png", 20, 20)).AssertRedirect("/login")
	client.ActingAs(&user).Upload("/trainers/"+trainer.ID, fields, webtest.FakeImage("photo", "portrait.png", 20, 20)).AssertForbidden()
	client.AssertDatabaseHas("trainers", db.Values{"id": trainer.ID, "photo_path": nil})
	for path, err := range storage.Use("public").AllFiles(client.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		t.Errorf("unauthorized request stored a photo: %s", path)
	}
}
