package configs

// SSOConfig berisi konfigurasi login otomatis (SSO) dari aplikasi Skanida Student via sianida.
type SSOConfig struct {
	VerifyURL string
	Secret    string
}

func GetSSOConfig() *SSOConfig {
	return &SSOConfig{
		VerifyURL: getEnv("SIANIDA_SSO_VERIFY_URL", "https://apps.smkn2semarang.sch.id/api/ujian/sso-verify"),
		Secret:    getEnv("SIANIDA_SSO_SECRET", ""),
	}
}

// SyncConfig berisi konfigurasi sinkronisasi data siswa dari sianida (GET /api/ujian/siswa).
type SyncConfig struct {
	URL    string
	Secret string
}

func GetSyncConfig() *SyncConfig {
	return &SyncConfig{
		URL:    getEnv("SIANIDA_SYNC_URL", "https://apps.smkn2semarang.sch.id/api/ujian/siswa"),
		Secret: getEnv("SIANIDA_SYNC_SECRET", ""),
	}
}
