package html

import (
	"fmt"
	"html"
	"os"
)

func Save(
	encodedText string,
	filename string,
) error {
	safeEncodedText := html.EscapeString(encodedText)
	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
</head>
<body>
    <p>%s</p>
</body>
</html>`,
		safeEncodedText,
	)

	htmlDocAsBytes := []byte(htmlDoc)
	err := os.WriteFile(filename, htmlDocAsBytes, 0644)
	if err != nil {
		return err
	}

	return nil
}
