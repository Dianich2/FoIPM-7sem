package space

import (
	"encoding/binary"
	"fmt"
	"strings"
)

func Encode(
	container string,
	message string,
) (string, error) {
	messageAsBytes := []byte(message)
	messageLen := uint32(len(messageAsBytes))
	lenAsBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lenAsBytes, messageLen)
	data := append(lenAsBytes, messageAsBytes...)

	bits := make([]byte, 0, len(data)*8)
	for _, curByte := range data {
		for i := 7; i >= 0; i-- {
			curBit := (curByte >> i) & 1
			bits = append(bits, curBit)
		}
	}

	gapsCount := 0
	i := 0
	for i < len(container) {
		if container[i] != ' ' {
			i++
			continue
		}

		pos := i
		for i < len(container) && container[i] == ' ' {
			i++
		}

		if pos > 0 && i < len(container) {
			gapsCount++
		}
	}

	if gapsCount < len(bits) {
		return "", fmt.Errorf("The message cannot be hidden in the current container")
	}

	var res strings.Builder
	bitIndex := 0
	i = 0
	for i < len(container) {
		if container[i] != ' ' {
			res.WriteByte(container[i])
			i++
			continue
		}

		pos := i
		for i < len(container) && container[i] == ' ' {
			i++
		}

		if pos > 0 && i < len(container) && bitIndex < len(bits) {
			if bits[bitIndex] == 1 {
				res.WriteString("  ")
			} else {
				res.WriteByte(' ')
			}

			bitIndex++
			continue
		}

		res.WriteString(container[pos:i])
	}

	return res.String(), nil
}

func Decode(container string) (string, error) {
	lengthBits := make([]byte, 0, 32)

	i := 0
	for i < len(container) && len(lengthBits) < 32 {
		if container[i] != ' ' {
			i++
			continue
		}

		pos := i
		for i < len(container) && container[i] == ' ' {
			i++
		}

		if pos > 0 && i < len(container) {
			spaceCount := i - pos
			if spaceCount == 1 {
				lengthBits = append(lengthBits, 0)
			} else if spaceCount == 2 {
				lengthBits = append(lengthBits, 1)
			} else {
				return "", fmt.Errorf("Invalid container")
			}
		}
	}

	if len(lengthBits) != 32 {
		return "", fmt.Errorf("Invalid container")
	}

	var messageLen uint32
	for j := range lengthBits {
		messageLen = (messageLen << 1) | uint32(lengthBits[j])
	}

	messageBitsCount := int(messageLen) * 8
	if messageBitsCount > len(container)-i {
		return "", fmt.Errorf("Invalid container")
	}

	messageBits := make([]byte, 0)

	for i < len(container) && len(messageBits) < messageBitsCount {
		if container[i] != ' ' {
			i++
			continue
		}

		pos := i
		for i < len(container) && container[i] == ' ' {
			i++
		}

		spaceCount := i - pos
		if spaceCount == 1 {
			messageBits = append(messageBits, 0)
		} else if spaceCount == 2 {
			messageBits = append(messageBits, 1)
		} else {
			return "", fmt.Errorf("Invalid container")
		}
	}

	if len(messageBits) != messageBitsCount {
		return "", fmt.Errorf("Invalid container")
	}

	messageBytes := make([]byte, 0, int(messageLen))
	for j := 0; j < len(messageBits); j += 8 {
		var curByte byte
		for i := 0; i < 8; i++ {
			curByte = (curByte << 1) | messageBits[j+i]
		}

		messageBytes = append(messageBytes, curByte)
	}

	return string(messageBytes), nil
}
