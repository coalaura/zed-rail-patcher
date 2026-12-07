package payload

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// The compressed stream contains either literal bytes or references to blocks in the stock editor.
// A completely different toolchain still works: unmatched blocks simply become literals.
const blockSize = 64 * 1024

func Encode(base, next io.Reader, output io.Writer) error {
	index := make(map[[sha256.Size]byte]int64)
	buffer := make([]byte, blockSize)

	for offset := int64(0); ; offset += int64(blockSize) {
		count, err := io.ReadFull(base, buffer)
		if count > 0 {
			index[sha256.Sum256(buffer[:count])] = offset
		}

		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}

		if err != nil {
			return err
		}
	}

	// Reuse the header across blocks because passing it to a writer can make it escape.
	var header [13]byte

	for {
		count, readErr := io.ReadFull(next, buffer)
		if count > 0 {
			offset, matched := index[sha256.Sum256(buffer[:count])]

			header[0] = 0
			binary.LittleEndian.PutUint32(header[1:5], uint32(count))

			data := header[:5]

			if matched {
				header[0] = 1
				binary.LittleEndian.PutUint64(header[5:], uint64(offset))

				data = header[:]
			}

			_, err := output.Write(data)
			if err != nil {
				return err
			}

			if !matched {
				_, err = output.Write(buffer[:count])
				if err != nil {
					return err
				}
			}
		}

		if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) {
			return nil
		}

		if readErr != nil {
			return readErr
		}
	}
}

func Decode(base io.ReaderAt, delta io.Reader, output io.Writer) error {
	var (
		header [5]byte
		offset [8]byte
	)

	buffer := make([]byte, blockSize)

	for {
		_, err := io.ReadFull(delta, header[:])
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		count := int(binary.LittleEndian.Uint32(header[1:]))
		if count == 0 || count > blockSize {
			return fmt.Errorf("invalid patch block size %d", count)
		}

		switch header[0] {
		case 0:
			_, err = io.ReadFull(delta, buffer[:count])
		case 1:
			_, err = io.ReadFull(delta, offset[:])
			if err == nil {
				_, err = base.ReadAt(buffer[:count], int64(binary.LittleEndian.Uint64(offset[:])))
			}
		default:
			return errors.New("invalid patch opcode")
		}

		if err != nil {
			return err
		}

		_, err = output.Write(buffer[:count])
		if err != nil {
			return err
		}
	}
}
