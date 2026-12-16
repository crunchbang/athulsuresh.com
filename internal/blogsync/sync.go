package blogsync

// Sync regenerates Hugo content from articles/ and books/.
func Sync(root string) error {
	return GenerateHugoContent(root)
}
