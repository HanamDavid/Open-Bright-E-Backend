package ports

import "github.com/HanamDavid/open-bright-e-backend/internal/core/domain"

type PatientRepository interface {
    GetByID(id string) (*domain.Patient, error)
    // Otros métodos
}
