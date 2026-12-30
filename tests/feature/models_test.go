package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAUsersTasksAndTaggedNotesAreStored(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}

	task := models.Task{UserID: user.ID, Name: "Pack"}
	if err := model.Create(ctx, &task); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(ctx, &models.SubTask{TaskID: task.ID, Name: "Socks"}); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(ctx, &models.Attachment{TaskID: task.ID, Name: "List", FilePath: "lists/packing.pdf"}); err != nil {
		t.Fatal(err)
	}

	note := models.Note{UserID: user.ID, Title: "Ideas"}
	if err := model.Create(ctx, &note); err != nil {
		t.Fatal(err)
	}

	tag := models.Tag{Name: "travel"}
	if err := model.Create(ctx, &tag); err != nil {
		t.Fatal(err)
	}

	if err := model.AttachTo(ctx, &note, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.User]().With("tasks.sub_tasks", "tasks.attachments", "notes.tags").Find(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(stored.Tasks) != 1 || len(stored.Notes) != 1 || len(stored.Notes[0].Tags) != 1 {
		t.Fatalf("relationships were not stored: %+v", stored)
	}

	if got := stored.Tasks[0]; got.DueDate != nil || len(got.SubTasks) != 1 || got.SubTasks[0].Name != "Socks" || len(got.Attachments) != 1 {
		t.Errorf("unexpected task: %+v", got)
	}

	if got := stored.Notes[0]; got.Color != "#0056c5" || got.Tags[0].ID != tag.ID {
		t.Errorf("unexpected note: %+v", got)
	}
}

func TestASyncedTaskKeepsItsID(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}

	id := uuid.New()
	if err := model.Create(ctx, &models.Task{ID: id, UserID: user.ID, Name: "From another device"}); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Find[models.Task](ctx, id); err != nil {
		t.Fatal(err)
	}
}

func TestSoftDeletedRowsAreHiddenButKept(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}

	kept := models.Task{UserID: user.ID, Name: "Kept"}
	if err := model.Create(ctx, &kept); err != nil {
		t.Fatal(err)
	}

	deleted := models.Task{UserID: user.ID, Name: "Deleted"}
	if err := model.Create(ctx, &deleted); err != nil {
		t.Fatal(err)
	}

	subTask := models.SubTask{TaskID: kept.ID, Name: "Deleted step"}
	if err := model.Create(ctx, &subTask); err != nil {
		t.Fatal(err)
	}

	note := models.Note{UserID: user.ID, Title: "Ideas"}
	if err := model.Create(ctx, &note); err != nil {
		t.Fatal(err)
	}

	tag := models.Tag{Name: "travel"}
	if err := model.Create(ctx, &tag); err != nil {
		t.Fatal(err)
	}

	if err := model.AttachTo(ctx, &note, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}

	if err := models.SoftDelete(ctx, &deleted); err != nil {
		t.Fatal(err)
	}

	if err := models.SoftDelete(ctx, &subTask); err != nil {
		t.Fatal(err)
	}

	if err := models.SoftDelete(ctx, &tag); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.User]().With("tasks.sub_tasks", "notes.tags").Find(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(stored.Tasks) != 1 || stored.Tasks[0].ID != kept.ID || len(stored.Tasks[0].SubTasks) != 0 || len(stored.Notes[0].Tags) != 0 {
		t.Errorf("deleted rows were not hidden: %+v", stored)
	}

	active, err := model.Query[models.Task]().Scope(models.Task{}.Active).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if active != 1 {
		t.Errorf("got %d active tasks, want 1", active)
	}

	tombstone, err := model.Find[models.Task](ctx, deleted.ID)
	if err != nil {
		t.Fatal(err)
	}

	if tombstone.DeletedAt == nil {
		t.Error("the deleted task has no deleted_at")
	}
}
