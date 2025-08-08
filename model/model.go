package model

import (
	"time"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"type:varchar(255);not null"`
	Email        string    `json:"email" gorm:"type:varchar(255);unique;not null"`
	PasswordHash string    `json:"-" gorm:"type:varchar(255);not null"`
	Role         string    `json:"role" gorm:"type:varchar(50);not null;comment:'ketua, sekretaris, anggota'"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type SuratMasuk struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	NoSurat         string    `json:"no_surat" gorm:"type:varchar(255);not null"`
	AsalSurat       string    `json:"asal_surat" gorm:"type:varchar(255);not null"`
	Perihal         string    `json:"perihal" gorm:"type:text;not null"`
	TanggalSurat    time.Time `json:"tanggal_surat" gorm:"type:date;not null"`
	TanggalDiterima time.Time `json:"tanggal_diterima" gorm:"type:date;not null"`
	FileSurat       string    `json:"file_surat" gorm:"type:varchar(255)"`
	Status          string    `json:"status" gorm:"type:varchar(50);not null;default:'Baru';comment:'Baru, Arsip'"`
	CreatedBy       uint      `json:"created_by" gorm:"not null"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relations
	Creator User `json:"creator" gorm:"foreignKey:CreatedBy;references:ID"`
}

type SuratKeluar struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	NoSurat      string    `json:"no_surat" gorm:"type:varchar(255);not null"`
	TujuanSurat  string    `json:"tujuan_surat" gorm:"type:varchar(255);not null"`
	Perihal      string    `json:"perihal" gorm:"type:text;not null"`
	TanggalSurat time.Time `json:"tanggal_surat" gorm:"type:date;not null"`
	FileSurat    string    `json:"file_surat" gorm:"type:varchar(255)"`
	Status       string    `json:"status" gorm:"type:varchar(50);not null;default:'Draft';comment:'Draft, Terkirim, Arsip'"`
	CreatedBy    uint      `json:"created_by" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relations
	Creator User `json:"creator" gorm:"foreignKey:CreatedBy;references:ID"`
}

type ArsipSurat struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	SuratID        uint      `json:"surat_id" gorm:"not null"`
	TipeSurat      string    `json:"tipe_surat" gorm:"type:varchar(50);not null;comment:'masuk atau keluar'"`
	Keterangan     string    `json:"keterangan" gorm:"type:text"`
	DiarsipkanOleh uint      `json:"diarsipkan_oleh" gorm:"not null"`
	TanggalArsip   time.Time `json:"tanggal_arsip" gorm:"autoCreateTime"`

	// Relations
	User User `json:"user" gorm:"foreignKey:DiarsipkanOleh;references:ID"`
}

func (User) TableName() string {
	return "users"
}

func (SuratMasuk) TableName() string {
	return "surat_masuk"
}

func (SuratKeluar) TableName() string {
	return "surat_keluar"
}

func (ArsipSurat) TableName() string {
	return "arsip_surat"
}
