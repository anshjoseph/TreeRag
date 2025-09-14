package utils

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Float32SliceToBytes converts a []float32 embedding into a []byte (little-endian)
func Float32SliceToBytes(floats []float32) ([]byte, error) {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.LittleEndian, floats)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// BytesToFloat32Slice converts a []byte back into []float32 (little-endian)
func BytesToFloat32Slice(data []byte) ([]float32, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid byte length: must be multiple of 4, got %d", len(data))
	}

	count := len(data) / 4
	floats := make([]float32, count)

	buf := bytes.NewReader(data)
	err := binary.Read(buf, binary.LittleEndian, &floats)
	if err != nil {
		return nil, err
	}

	return floats, nil
}
