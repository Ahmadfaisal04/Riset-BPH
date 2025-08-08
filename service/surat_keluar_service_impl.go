package service

import (
	"errors"
	"project-bph-sekretaris/dto"
	"project-bph-sekretaris/model"
	"project-bph-sekretaris/repository"

	"gorm.io/gorm"
)

type suratKeluarServiceImpl struct {
	suratKeluarRepo repository.SuratKeluarRepository
}

func NewSuratKeluarService(suratKeluarRepo repository.SuratKeluarRepository) SuratKeluarService {
	return &suratKeluarServiceImpl{
		suratKeluarRepo: suratKeluarRepo,
	}
}

func (s *suratKeluarServiceImpl) Create(request dto.SuratKeluarRequest, createdBy uint) (*model.SuratKeluar, error) {
	suratKeluar := &model.SuratKeluar{
		NoSurat:      request.NoSurat,
		TujuanSurat:  request.TujuanSurat,
		Perihal:      request.Perihal,
		TanggalSurat: request.TanggalSurat,
		FileSurat:    request.FileSurat,
		Status:       request.Status,
		CreatedBy:    createdBy,
	}

	if suratKeluar.Status == "" {
		suratKeluar.Status = "Draft"
	}

	err := s.suratKeluarRepo.Create(suratKeluar)
	if err != nil {
		return nil, err
	}

	return s.suratKeluarRepo.GetByID(suratKeluar.ID)
}

func (s *suratKeluarServiceImpl) GetByID(id uint) (*model.SuratKeluar, error) {
	suratKeluar, err := s.suratKeluarRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("surat keluar not found")
		}
		return nil, err
	}
	return suratKeluar, nil
}

func (s *suratKeluarServiceImpl) GetAll() ([]model.SuratKeluar, int64, error) {
	suratKeluar, err := s.suratKeluarRepo.GetAll()
	if err != nil {
		return nil, 0, err
	}

	count, err := s.suratKeluarRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return suratKeluar, count, nil
}

func (s *suratKeluarServiceImpl) GetByCreatedBy(createdBy uint) ([]model.SuratKeluar, error) {
	return s.suratKeluarRepo.GetByCreatedBy(createdBy)
}

func (s *suratKeluarServiceImpl) GetByStatus(status string) ([]model.SuratKeluar, error) {
	return s.suratKeluarRepo.GetByStatus(status)
}

func (s *suratKeluarServiceImpl) Update(id uint, request dto.SuratKeluarUpdateRequest) (*model.SuratKeluar, error) {
	suratKeluar, err := s.suratKeluarRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("surat keluar not found")
		}
		return nil, err
	}

	// Update fields if provided
	if request.NoSurat != "" {
		suratKeluar.NoSurat = request.NoSurat
	}
	if request.TujuanSurat != "" {
		suratKeluar.TujuanSurat = request.TujuanSurat
	}
	if request.Perihal != "" {
		suratKeluar.Perihal = request.Perihal
	}
	if !request.TanggalSurat.IsZero() {
		suratKeluar.TanggalSurat = request.TanggalSurat
	}
	if request.FileSurat != "" {
		suratKeluar.FileSurat = request.FileSurat
	}
	if request.Status != "" {
		suratKeluar.Status = request.Status
	}

	err = s.suratKeluarRepo.Update(suratKeluar)
	if err != nil {
		return nil, err
	}

	return s.suratKeluarRepo.GetByID(id)
}

func (s *suratKeluarServiceImpl) Delete(id uint) error {
	_, err := s.suratKeluarRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("surat keluar not found")
		}
		return err
	}

	return s.suratKeluarRepo.Delete(id)
}
