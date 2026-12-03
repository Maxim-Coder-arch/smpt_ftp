package ftpclient

import (
	"fmt"
	"regexp"
	"strconv"
)

var passivePattern = regexp.MustCompile(`\((\d{1,3}),(\d{1,3}),(\d{1,3}),(\d{1,3}),(\d{1,3}),(\d{1,3})\)`)

func ParsePassive(line string) (string, int, error) {
	match := passivePattern.FindStringSubmatch(line)
	if match == nil {
		return "", 0, fmt.Errorf("ftp: malformed passive reply %q", line)
	}

	values := make([]int, 6)

	for i := range values {
		value, err := strconv.Atoi(match[i+1])
		if err != nil || value < 0 || value > 255 {
			return "", 0, fmt.Errorf("ftp: invalid passive reply value %q", match[i+1])
		}

		values[i] = value
	}

	host := fmt.Sprintf("%d.%d.%d.%d", values[0], values[1], values[2], values[3])
	port := values[4]*256 + values[5]

	if port == 0 {
		return "", 0, fmt.Errorf("ftp: passive reply contains zero port")
	}

	return host, port, nil
}
