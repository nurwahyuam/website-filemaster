// Package models memetakan tabel. Skema ditentukan oleh migrations/, bukan AutoMigrate.
package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	StatusCancelled  = "cancelled"
)

type User struct {
	ID           uint64 `gorm:"primaryKey" json:"-"`
	UUID         string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         string `gorm:"default:user" json:"role"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `json:"-"`
}

type UserSetting struct {
	UserID      uint64 `gorm:"primaryKey;autoIncrement:false"`
	Language    string `gorm:"default:id"`
	KeepHistory *bool  `gorm:"default:true"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type File struct {
	ID           uint64  `gorm:"primaryKey" json:"-"`
	UUID         string  `json:"id"`
	UserID       *uint64 `json:"-"`
	GuestID      *string `json:"-"`
	OriginalName string  `json:"name"`
	StorageKey   string  `json:"-"`
	MimeType     string  `json:"mimeType"`
	Extension    string  `json:"extension"`
	SizeBytes    uint64  `json:"size"`
	SHA256       string  `gorm:"column:sha256" json:"-"`
	ExpiresAt    time.Time
	PurgedAt     *time.Time
	CreatedAt    time.Time
}

type ProcessingJob struct {
	ID           uint64  `gorm:"primaryKey" json:"-"`
	UUID         string  `json:"id"`
	UserID       *uint64 `json:"-"`
	GuestID      *string `json:"-"`
	Category     string  `json:"category"`
	Operation    string  `json:"operation"`
	Status       string  `gorm:"default:pending" json:"status"`
	Progress     uint8   `json:"progress"`
	ErrorCode    *string `json:"errorCode,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
	StartedAt    *time.Time
	FinishedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type JobFile struct {
	JobID    uint64 `gorm:"primaryKey;autoIncrement:false"`
	FileID   uint64
	Role     string `gorm:"primaryKey"`
	Position uint   `gorm:"primaryKey;autoIncrement:false"`
}

type ConversionJob struct {
	JobID        uint64 `gorm:"primaryKey;autoIncrement:false"`
	SourceFormat string
	TargetFormat string
	Options      *string
}

type CompressionJob struct {
	JobID        uint64 `gorm:"primaryKey;autoIncrement:false"`
	Level        string
	Options      *string
	OriginalSize uint64
	ResultSize   *uint64
}

type PDFJob struct {
	JobID      uint64 `gorm:"primaryKey;autoIncrement:false"`
	PageRanges *string
	Options    *string
	TotalPages *uint
}

func (PDFJob) TableName() string { return "pdf_jobs" }

type DownloadLog struct {
	ID           uint64 `gorm:"primaryKey"`
	FileID       uint64
	UserID       *uint64
	IPHash       string `gorm:"column:ip_hash"`
	UserAgent    *string
	DownloadedAt time.Time `gorm:"autoCreateTime"`
}
