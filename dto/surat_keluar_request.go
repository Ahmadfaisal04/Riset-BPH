package dto

import "time"

type SuratKeluarRequest struct {
	NoSurat      string    `json:"no_surat" binding:"required"`
	TujuanSurat  string    `json:"tujuan_surat" binding:"required"`
	Perihal      string    `json:"perihal" binding:"required"`
	TanggalSurat time.Time `json:"tanggal_surat" binding:"required"`
	FileSurat    string    `json:"file_surat"`
	Status       string    `json:"status" binding:"omitempty,oneof=Draft Terkirim Arsip"`
}

type SuratKeluarUpdateRequest struct {
	NoSurat      string    `json:"no_surat"`
	TujuanSurat  string    `json:"tujuan_surat"`
	Perihal      string    `json:"perihal"`
	TanggalSurat time.Time `json:"tanggal_surat"`
	FileSurat    string    `json:"file_surat"`
	Status       string    `json:"status" binding:"omitempty,oneof=Draft Terkirim Arsip"`
}
