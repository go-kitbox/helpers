package invite_code

import (
	"fmt"
	"strings"
)

// CustomBase58Chars defines a custom Base58 character set
//
//	数字 (0-9) 缺失： 0    大写字母 (A-Z) 缺失： I, O  小写字母 (a-z) 缺失：  l
const CustomBase58Chars = "LMNPQRSTUV123456789ABCghijkmnopqDEFGHdefrstuJKWXYZabcvwxyz"

// Base58Encode encodes an int64 UID into a custom Base58 string
func Base58Encode(uid int64) string {
	if uid == 0 {
		return string(CustomBase58Chars[0])
	}

	result := strings.Builder{}
	base := int64(len(CustomBase58Chars))
	for uid > 0 {
		remainder := uid % base
		result.WriteByte(CustomBase58Chars[remainder])
		uid /= base
	}

	// Reverse the string since the encoding is from least significant to most
	encoded := []rune(result.String())
	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded)
}

// Base58Decode decodes a custom Base58 string back into an int64 UID
func Base58Decode(encoded string) (int64, error) {
	var uid int64
	base := int64(len(CustomBase58Chars))

	for _, char := range encoded {
		index := strings.IndexRune(CustomBase58Chars, char)
		if index == -1 {
			return 0, fmt.Errorf("invalid character '%c' in Base58 string", char)
		}
		uid = uid*base + int64(index)
	}

	return uid, nil
}

// EnCode 通过租户ID和用户ID获取邀请码
func EnCode(tenantId int64, uid int64) (rs string, err error) {
	if tenantId == 0 || uid == 0 {
		return "", fmt.Errorf("tenantId or uid is 0")
	}
	tenantEncoded := Base58Encode(tenantId)
	uidEncoded := Base58Encode(uid)
	return tenantEncoded + "0" + uidEncoded, nil
}

// DeCode 通过邀请码获取租户ID和用户ID
func DeCode(code string) (tenantId int64, uid int64, err error) {
	parts := strings.Split(code, "0")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid encoded string format")
	}

	tenantId, err = Base58Decode(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("error decoding tenantId: %w", err)
	}

	uid, err = Base58Decode(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("error decoding UID: %w", err)
	}

	return tenantId, uid, nil
}

// DeTypeChannelPosition 获取类型ID,渠道ID,位置ID
func DeTypeChannelPosition(code string) (typeId int64, channelId int64, positionId int64, err error) {
	parts := strings.Split(code, "0")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid encoded string format")
	}

	typeId, err = Base58Decode(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error decoding typeId: %w", err)
	}

	channelId, err = Base58Decode(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error decoding channelId: %w", err)
	}

	positionId, err = Base58Decode(parts[2])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error decoding positionId: %w", err)
	}

	return typeId, channelId, positionId, nil
}

// EnAll 通过租户ID和用户ID,,类型ID,渠道ID,位置ID 获取邀请码
func EnAll(tenantId int64, uid int64, typeId int64, channelId int64, positionId int64) (rs string, err error) {
	code, err := EnCode(tenantId, uid)
	if err != nil {
		return "", err
	}
	typeIdEncoded := Base58Encode(typeId)
	channelIdEncoded := Base58Encode(channelId)
	positionIdEncoded := Base58Encode(positionId)
	return code + "I" + typeIdEncoded + "0" + channelIdEncoded + "0" + positionIdEncoded, nil
}

// DeAll 获取租户ID,用户ID,类型ID,渠道ID,位置ID
func DeAll(code string) (tenantId int64, uid int64, typeId int64, channelId int64, positionId int64, err error) {
	parts := strings.Split(code, "I")
	tenantId, uid, err = DeCode(parts[0])
	if err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("error decoding DeCode: %w", err)
	}
	typeId, channelId, positionId, err = DeTypeChannelPosition(parts[1])
	if err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("error decoding DeTypeChannelPosition: %w", err)
	}
	return tenantId, uid, typeId, channelId, positionId, nil
}
