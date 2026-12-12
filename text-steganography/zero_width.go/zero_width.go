package zerowidth

import (
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	zero rune = '\u200B'
	one  rune = '\u200C'
)

func Encode(
	container string,
	message string,
) (string, error) {
	if len(container) < 1 {
		return "", fmt.Errorf("Invalid container")
	}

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

	runes := make([]rune, 0, len(bits))
	for _, bit := range bits {
		if bit == 0 {
			runes = append(runes, zero)
			continue
		}
		runes = append(runes, one)
	}

	var res strings.Builder

	containerAsRunes := []rune(container)

	res.WriteRune(containerAsRunes[0])
	for _, curRune := range runes {
		res.WriteRune(curRune)
	}

	for _, c := range containerAsRunes[1:] {
		res.WriteRune(c)
	}

	return res.String(), nil
}

func Decode(container string) (string, error) {
	containerAsRunes := []rune(container)
	if len(containerAsRunes) < 33 {
		return "", fmt.Errorf("Invalid container")
	}

	lengthRunes := containerAsRunes[1:33]

	var messageLen uint32
	for j := range lengthRunes {
		var curBit byte
		if lengthRunes[j] == zero {
			curBit = 0
		} else if lengthRunes[j] == one {
			curBit = 1
		} else {
			return "", fmt.Errorf("Invalid container")
		}

		messageLen = (messageLen << 1) | uint32(curBit)
	}

	messageBitsCount := int(messageLen) * 8
	if len(containerAsRunes) < 33+messageBitsCount {
		return "", fmt.Errorf("Invalid container")
	}

	messageRunes := containerAsRunes[33 : 33+messageBitsCount]

	messageBytes := make([]byte, 0, int(messageLen))
	for j := 0; j < len(messageRunes); j += 8 {
		var curByte byte
		for i := 0; i < 8; i++ {
			var curBit byte
			if messageRunes[j+i] == zero {
				curBit = 0
			} else if messageRunes[j+i] == one {
				curBit = 1
			} else {
				return "", fmt.Errorf("Invalid container")
			}

			curByte = (curByte << 1) | curBit
		}

		messageBytes = append(messageBytes, curByte)
	}

	return string(messageBytes), nil
}
