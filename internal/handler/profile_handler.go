	package handler

	import (
		"encoding/json"
		"net/http"
		"gorm.io/gorm"
		"be_portofolio/internal/entity"
		"github.com/gin-gonic/gin"
		"log/slog"
		"be_portofolio/internal/usecase"
	)
		type UpdateProfileRequest struct {
		FullName   *string `json:"full_name"`
		Title      *string `json:"title"`
		Location   *string `json:"location"`
		About      *string `json:"about"`
		GithubURL  *string `json:"github_url"`
		LinkedinURL *string `json:"linkedin_url"`
		Email      *string `json:"email"`
		Phone      *string `json:"phone"`

		}
	type ProfileHandler struct {
		usecase usecase.ProfileUsecase
		db *gorm.DB
	}
	func NewProfileHandler(
		uc usecase.ProfileUsecase,
		db *gorm.DB,
	) *ProfileHandler {

		return &ProfileHandler{
			usecase: uc,
			db:      db,
		}
	}

	func (h *ProfileHandler) GetProfile(
		c *gin.Context,
	) {

		data, err := h.usecase.GetProfile()

		if err != nil {

			c.JSON(
				http.StatusInternalServerError,
				gin.H{
					"message": err.Error(),
				},
			)

			return
		}

		c.JSON(
			http.StatusOK,
			gin.H{
				"success": true,
					"data": data,
			},
		)
	}
 

// Pastikan struktur handler Anda memiliki akses ke logger, atau gunakan slog.Error langsung
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	profileID := c.Param("id")
	if profileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id profil harus disediakan"})
		return
	}

	var profile entity.Profile

	// 1. Ambil data profil dari database berdasarkan ID yang dikirim
	if err := h.db.First(&profile, "id = ?", profileID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			slog.Warn("profil tidak ditemukan", "id", profileID)
			c.JSON(http.StatusNotFound, gin.H{"error": "profil tidak ditemukan"})
			return		
		}

		// Log error spesifik dengan context data yang relevan untuk memudahkan debugging
		slog.Error("gagal mengambil data profil", 
			"error", err, 
			"id", profileID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memuat data profil"})
		return
	}

	var req UpdateProfileRequest
 
	// 2. Bind data JSON dari request body, dan tolak field tak dikenal
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		slog.Warn("gagal parsing JSON dari client", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "parameter data tidak valid", "details": err.Error()})
		return
	}

	// Pastikan tidak ada token JSON tambahan
	if decoder.More() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "parameter data tidak valid", "details": "body hanya boleh berisi satu objek JSON"})
		return
	}

	if req.FullName != nil {
		profile.FullName = *req.FullName
	}
	if req.Title != nil {
		profile.Title = *req.Title
	}
	if req.Location != nil {
		profile.Location = *req.Location
	}
	if req.About != nil {
		profile.About = *req.About
	}
	if req.GithubURL != nil {
		profile.GithubURL = *req.GithubURL
	}
	if req.LinkedinURL != nil {
		profile.LinkedinURL = *req.LinkedinURL
	}
	if req.Email != nil {
		profile.Email = *req.Email
	}
	if req.Phone != nil {
		profile.Phone = *req.Phone
	}

	// 3. Simpan perubahan ke database
if err := h.db.Model(&profile).Omit("ID").Updates(profile).Error; err != nil {
				slog.Error("gagal menyimpan pembaruan profil ke database", 
			"error", err, 
			"profile_id", profile.Id,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui profil"})
		return
	}

	// 4. Log sukses dan kirim respons
	slog.Info("profil berhasil diperbarui", "profile_id", profile.Id)
	c.JSON(http.StatusOK, profile)
}