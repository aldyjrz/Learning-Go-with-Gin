package repository

import (
    "be_portofolio/internal/entity" 
    "gorm.io/gorm"
)

type ProfileRepository interface {
    GetProfile() (*entity.Profile, error)
}

type profileRepository struct {
    db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
    return &profileRepository{db}
}

func (r *profileRepository) GetProfile() (*entity.Profile, error) {

    var profile entity.Profile

    err := r.db.First(&profile).Error

    return &profile, err
}