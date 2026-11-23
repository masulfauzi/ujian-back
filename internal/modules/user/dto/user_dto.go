package dto

import "time"

// CreateUserRequest mendaftarkan akun admin/guru.
// Password kosong = login memakai username & password sianida (disarankan untuk guru).
// Password diisi = akun lokal (mis. akun cadangan saat sianida tidak bisa diakses).
type CreateUserRequest struct {
	// Username login. Untuk login via sianida harus sama dengan username sianida.
	Username string `json:"username" validate:"required,max=100" example:"budi.santoso"`
	Name     string `json:"name" validate:"required,max=255" example:"Budi Santoso"`
	// Opsional; kosong diisi otomatis <username>@sianida.local
	Email string `json:"email" validate:"omitempty,email" example:""`
	// Opsional; saat ini hanya "admin" (default)
	Role string `json:"role" validate:"omitempty,oneof=admin" example:"admin" enums:"admin"`
	// Kosong = login via sianida (disarankan untuk guru). Diisi (min 6) = akun lokal.
	Password string `json:"password" validate:"omitempty,min=6" example:""`
}

// UpdateUserRequest: field kosong/tidak dikirim berarti tidak diubah.
// Password: tidak dikirim (null) = tidak diubah, "" = pindah ke login sianida, diisi = set password lokal.
type UpdateUserRequest struct {
	Name  string `json:"name" validate:"omitempty,max=255" example:"Budi S."`
	Email string `json:"email" validate:"omitempty,email" example:"budi@smkn2semarang.sch.id"`
	Role  string `json:"role" validate:"omitempty,oneof=admin" example:"admin" enums:"admin"`
	// active = bisa login, inactive = tidak bisa login
	Status string `json:"status" validate:"omitempty,oneof=active inactive" example:"active" enums:"active,inactive"`
	// Tidak dikirim/null = tidak diubah, "" = pindah ke login via sianida, diisi (min 6) = set password lokal
	Password *string `json:"password" validate:"omitempty" example:""`
}

type UserResponse struct {
	ID       string `json:"id" example:"5f2c7a1e-8b3d-4c6a-9e21-0d4b7f9a1c33"`
	Username string `json:"username" example:"budi.santoso"`
	Name     string `json:"name" example:"Budi Santoso"`
	Email    string `json:"email" example:"budi.santoso@sianida.local"`
	Role     string `json:"role" example:"admin"`
	Status   string `json:"status" example:"active" enums:"active,inactive"`
	// true = login memakai password sianida, false = memakai password lokal
	LoginSianida bool      `json:"login_sianida" example:"true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
