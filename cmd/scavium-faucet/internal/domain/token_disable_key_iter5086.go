package domain

// ValidTokenDisableReplayKey5086 is the single durable replay-key policy used
// by the HTTP-facing adapter and direct SQLite writers. Keys are opaque: never
// trim, case-fold or otherwise canonicalize them, since that aliases requests.
func ValidTokenDisableReplayKey5086(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e || key[i] == ',' {
			return false
		}
	}
	return true
}
