package brc

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"brc-go/internal/station"
)

const (
	hashTableSize  = 1 << 16
	readBufferSize = 1 << 20
)

func splitFileIntoChunks(file *os.File, count int) ([]io.Reader, error) {
	if count <= 0 {
		return nil, fmt.Errorf("chunk count must be positive")
	}

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	totalSize := info.Size()
	if totalSize == 0 {
		return nil, nil
	}

	boundaries := make([]int64, count+1)
	boundaries[count] = totalSize
	for i := 1; i < count; i++ {
		offset := totalSize * int64(i) / int64(count)
		boundaries[i], err = nextLineStart(file, offset, totalSize)
		if err != nil {
			return nil, err
		}
	}

	chunks := make([]io.Reader, 0, count)
	for i := 0; i < count; i++ {
		start, end := boundaries[i], boundaries[i+1]
		if end > start {
			chunks = append(chunks, io.NewSectionReader(file, start, end-start))
		}
	}
	return chunks, nil
}

func nextLineStart(file *os.File, offset, fileSize int64) (int64, error) {
	if offset <= 0 || offset >= fileSize {
		return offset, nil
	}

	var previous [1]byte
	if _, err := file.ReadAt(previous[:], offset-1); err != nil {
		return 0, err
	}
	if previous[0] == '\n' {
		return offset, nil
	}

	reader := bufio.NewReader(io.NewSectionReader(file, offset, fileSize-offset))
	prefix, err := reader.ReadString('\n')
	if err == io.EOF {
		return fileSize, nil
	}
	if err != nil {
		return 0, err
	}
	return offset + int64(len(prefix)), nil
}

func processChunk(reader io.Reader) (*station.Table, error) {
	table := station.NewTable(hashTableSize)
	buffer := make([]byte, readBufferSize+128)
	buffered := 0

	for {
		n, err := reader.Read(buffer[buffered:])
		if err != nil && err != io.EOF {
			return nil, err
		}

		end := buffered + n
		consumed, parseErr := processMeasurements(buffer[:end], table, err == io.EOF)
		if parseErr != nil {
			return nil, parseErr
		}
		buffered = copy(buffer, buffer[consumed:end])

		if err == io.EOF {
			return table, nil
		}
		if buffered == len(buffer) {
			return nil, fmt.Errorf("measurement exceeds %d bytes", len(buffer))
		}
	}
}
