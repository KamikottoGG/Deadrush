package parser

import (
	"deadrush/internal/normalizer"
	"strings"

	"os"

	"golang.org/x/sync/errgroup"
)

func saveContentFile(fp, fc string) error {

	f, err := os.Create(fp)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	_, err = f.WriteString(fc)

	return err
}

func SaveParsedFiles(urls []normalizer.NormalizedURL, dir string) error {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	var wg errgroup.Group
	for _, u := range urls {
		wg.Go(func() error {
			return saveContentFile(dir+"/"+normalizer.FormatFileName(u.URL), u.Content)
		})
	}

	err := wg.Wait()
	if err != nil {
		return err
	}
	return nil
}

func SaveParsedFile(urls []normalizer.NormalizedURL, dir string) error {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	sb := strings.Builder{}

	for _, u := range urls {
		sb.WriteString("<=========== START OF FILE ==============>\n")
		sb.WriteString("<=========== START OF FILE METADATA ==============>\n")
		sb.WriteString("FILENAME: ")
		sb.WriteString(dir + "/" + normalizer.FormatFileName(u.URL))
		sb.WriteByte('\n')
		sb.WriteString("PARSED FROM: ")
		sb.WriteString(dir + "/" + normalizer.FormatFileName(u.URL))
		sb.WriteByte('\n')
		sb.WriteString("<=========== END OF FILE METADATA ==============>\n")
		sb.WriteByte('\n')
		sb.WriteString(u.Content)
		sb.WriteByte('\n')
		sb.WriteString("<=========== END OF FILE ==============>")
		sb.WriteByte('\n')
	}

	return saveContentFile(dir+"/output.txt", sb.String())
}
