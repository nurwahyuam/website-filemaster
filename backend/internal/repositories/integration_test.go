package repositories_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/filemaster/backend/internal/config"
	"github.com/filemaster/backend/internal/database"
	"github.com/filemaster/backend/internal/models"
	"github.com/filemaster/backend/internal/repositories"
	"github.com/google/uuid"
)

// Butuh MySQL yang sudah dimigrasi: TEST_DB_PASSWORD=... go test ./...
func TestSchemaAndJobRepository(t *testing.T) {
	pw := os.Getenv("TEST_DB_PASSWORD")
	if pw == "" {
		t.Skip("TEST_DB_PASSWORD kosong")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, config.DB{Host: "127.0.0.1", Port: "3306", Name: "filemaster_db",
		User: "filemaster", Password: pw, MaxOpen: 5, MaxIdle: 2, MaxLifetime: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin() // semua data uji dibatalkan di akhir
	defer tx.Rollback()
	must := func(v any) {
		t.Helper()
		if err := tx.Create(v).Error; err != nil {
			t.Fatalf("%T: %v", v, err)
		}
	}

	user := models.User{UUID: uuid.NewString(), Name: "Uji", Email: uuid.NewString() + "@example.com", PasswordHash: "x"}
	must(&user)
	must(&models.UserSetting{UserID: user.ID})
	file := models.File{UUID: uuid.NewString(), UserID: &user.ID, OriginalName: "a.pdf", StorageKey: uuid.NewString(),
		MimeType: "application/pdf", Extension: "pdf", SizeBytes: 10, SHA256: string(make([]byte, 0)), ExpiresAt: time.Now().Add(time.Hour)}
	must(&file)
	must(&models.DownloadLog{FileID: file.ID, UserID: &user.ID, IPHash: "x"})

	repo := repositories.NewJobRepository(tx)
	newJob := func() *models.ProcessingJob {
		return &models.ProcessingJob{UUID: uuid.NewString(), UserID: &user.ID, Category: "pdf", Operation: "split"}
	}
	opts := `{"a":1}`
	conv := &models.ConversionJob{SourceFormat: "pdf", TargetFormat: "png", Options: &opts}
	comp := &models.CompressionJob{Level: "low", OriginalSize: 10}
	pdf := &models.PDFJob{Options: &opts}
	job := newJob()
	for _, c := range []struct {
		job    *models.ProcessingJob
		detail any
		set    func(uint64)
	}{
		{job, pdf, func(id uint64) { pdf.JobID = id }},
		{newJob(), conv, func(id uint64) { conv.JobID = id }},
		{newJob(), comp, func(id uint64) { comp.JobID = id }},
	} {
		if err := repo.Create(ctx, c.job, []uint64{file.ID}, c.detail, c.set); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.FindOwned(ctx, job.UUID, repositories.Owner{UserID: &user.ID})
	if err != nil || got.Status != models.StatusPending {
		t.Fatalf("pemilik: %v", err)
	}
	other := user.ID + 1
	if _, err := repo.FindOwned(ctx, job.UUID, repositories.Owner{UserID: &other}); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("pengguna lain harus ditolak: %v", err)
	}

	bad := newJob() // file input tidak ada: seluruh transaksi harus batal
	if err := repo.Create(ctx, bad, []uint64{1 << 60}, nil, nil); err == nil {
		t.Fatal("harus gagal karena foreign key")
	}
	var n int64
	tx.Model(&models.ProcessingJob{}).Where("uuid = ?", bad.UUID).Count(&n)
	if n != 0 {
		t.Fatal("job tidak di-rollback")
	}
}
