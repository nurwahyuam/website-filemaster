// Package repositories berisi akses data.
package repositories

import (
	"context"
	"errors"

	"github.com/filemaster/backend/internal/models"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("data tidak ditemukan")

// Owner adalah pengguna login (UserID) atau tamu (GuestID).
type Owner struct {
	UserID  *uint64
	GuestID *string
}

type JobRepository struct{ db *gorm.DB }

func NewJobRepository(db *gorm.DB) *JobRepository { return &JobRepository{db} }

// Create menyimpan job, detailnya, dan daftar file input dalam satu transaksi.
// detail boleh nil (job arsip); setJobID mengisi foreign key setelah ID terbentuk.
func (r *JobRepository) Create(ctx context.Context, job *models.ProcessingJob, inputIDs []uint64, detail any, setJobID func(uint64)) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(job).Error; err != nil {
			return err
		}
		for i, id := range inputIDs {
			link := models.JobFile{JobID: job.ID, FileID: id, Role: "input", Position: uint(i)}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		if detail == nil {
			return nil
		}
		setJobID(job.ID)
		return tx.Create(detail).Error
	})
}

// FindOwned hanya mengembalikan job milik owner.
func (r *JobRepository) FindOwned(ctx context.Context, uuid string, o Owner) (*models.ProcessingJob, error) {
	q := r.db.WithContext(ctx).Where("uuid = ?", uuid)
	switch {
	case o.UserID != nil:
		q = q.Where("user_id = ?", *o.UserID)
	case o.GuestID != nil && *o.GuestID != "":
		q = q.Where("user_id IS NULL AND guest_id = ?", *o.GuestID)
	default:
		return nil, ErrNotFound
	}
	var job models.ProcessingJob
	if err := q.Take(&job).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	return &job, nil
}
