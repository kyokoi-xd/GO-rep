func getEncryptedString(s string, k int) string {
	var res string
	chars := []rune(s)
	n := len(chars)

	for i := 0; i < n; i++ {
		newIndex := (i + k) % n
		res += string(chars[newIndex])
	}

	return res
}