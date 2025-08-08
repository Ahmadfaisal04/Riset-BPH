package controller

import (
	"net/http"
	"project-bph-sekretaris/dto"
	"project-bph-sekretaris/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type suratKeluarControllerImpl struct {
	suratKeluarService service.SuratKeluarService
}

func NewSuratKeluarController(suratKeluarService service.SuratKeluarService) SuratKeluarController {
	return &suratKeluarControllerImpl{
		suratKeluarService: suratKeluarService,
	}
}

func (ctrl *suratKeluarControllerImpl) Create(c *gin.Context) {
	var request dto.SuratKeluarRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.SuratKeluarResponse{
			Status:  "error",
			Message: "Unauthorized",
		})
		return
	}

	suratKeluar, err := ctrl.suratKeluarService.Create(request, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuratKeluarResponse{
		Status:  "success",
		Message: "Surat keluar created successfully",
		Data:    suratKeluar,
	})
}

func (ctrl *suratKeluarControllerImpl) GetAll(c *gin.Context) {
	suratKeluar, total, err := ctrl.suratKeluarService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.SuratKeluarListResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuratKeluarListResponse{
		Status:  "success",
		Message: "Surat keluar retrieved successfully",
		Data:    suratKeluar,
		Total:   total,
	})
}

func (ctrl *suratKeluarControllerImpl) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarResponse{
			Status:  "error",
			Message: "Invalid ID format",
		})
		return
	}

	suratKeluar, err := ctrl.suratKeluarService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuratKeluarResponse{
		Status:  "success",
		Message: "Surat keluar retrieved successfully",
		Data:    suratKeluar,
	})
}

func (ctrl *suratKeluarControllerImpl) GetByStatus(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarListResponse{
			Status:  "error",
			Message: "Status parameter is required",
		})
		return
	}

	suratKeluar, err := ctrl.suratKeluarService.GetByStatus(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.SuratKeluarListResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuratKeluarListResponse{
		Status:  "success",
		Message: "Surat keluar retrieved successfully",
		Data:    suratKeluar,
		Total:   int64(len(suratKeluar)),
	})
}

func (ctrl *suratKeluarControllerImpl) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarResponse{
			Status:  "error",
			Message: "Invalid ID format",
		})
		return
	}

	var request dto.SuratKeluarUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	suratKeluar, err := ctrl.suratKeluarService.Update(uint(id), request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuratKeluarResponse{
		Status:  "success",
		Message: "Surat keluar updated successfully",
		Data:    suratKeluar,
	})
}

func (ctrl *suratKeluarControllerImpl) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.SuratKeluarResponse{
			Status:  "error",
			Message: "Invalid ID format",
		})
		return
	}

	err = ctrl.suratKeluarService.Delete(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.SuratKeluarResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuratKeluarResponse{
		Status:  "success",
		Message: "Surat keluar deleted successfully",
	})
}
