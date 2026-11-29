package sqlite

// validAdminTokenKey4463 matches the HTTP control-key boundary for direct
// store callers, which may bypass HTTP validation entirely.
func validAdminTokenKey4463(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if c < 0x21 || c > 0x7e || c == ',' {
			return false
		}
	}
	return true
}
