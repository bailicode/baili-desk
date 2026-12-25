package selfupdate

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// parseHDIUtilPlistMountPoint extracts the mount-point string from `hdiutil attach -plist` output.
// Kept in a platform-independent file so unit tests run on Windows/Linux CI as well as macOS.
func parseHDIUtilPlistMountPoint(plistXML []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(plistXML))
	waitingForValue := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "key":
			var key string
			if err := dec.DecodeElement(&key, &start); err != nil {
				return "", fmt.Errorf("解析 hdiutil plist key 失败: %w", err)
			}
			waitingForValue = strings.TrimSpace(key) == "mount-point"
		case "string":
			if waitingForValue {
				var mount string
				if err := dec.DecodeElement(&mount, &start); err != nil {
					return "", fmt.Errorf("解析 hdiutil plist mount-point 失败: %w", err)
				}
				mount = strings.TrimSpace(mount)
				if mount != "" {
					return mount, nil
				}
				waitingForValue = false
			}
		default:
			if waitingForValue {
				waitingForValue = false
			}
		}
	}
	return "", fmt.Errorf("无法从 hdiutil plist 输出中确定挂载点")
}
