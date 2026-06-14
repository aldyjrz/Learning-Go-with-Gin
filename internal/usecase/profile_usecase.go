package usecase

import (
    "be_portofolio/internal/entity"
    "be_portofolio/internal/repository"
)

type ProfileUsecase interface {
    GetProfile() (*entity.Profile, error)
}

type profileUsecase struct {
    repo repository.ProfileRepository
}

func NewProfileUsecase(
    repo repository.ProfileRepository,
) ProfileUsecase {

    return &profileUsecase{repo}
}

func (u *profileUsecase) GetProfile() (
    *entity.Profile,
    error,
) {
    return u.repo.GetProfile()
}