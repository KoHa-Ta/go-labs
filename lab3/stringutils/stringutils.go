package stringutils

// Reverse принимает строку и возвращает её перевернутую версию
// Работает корректно с кириллицей, так как использует rune
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}