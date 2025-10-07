package firmwaredownload

type ChunkData struct {
	ChunkSizeH *int64
	TotalRead  *int64
	FileSize   *uint
	Hash       *string
	ChunkHash  *string
}
