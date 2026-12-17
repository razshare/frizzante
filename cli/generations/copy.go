package generations

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/embeds"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Copy(options CopyOptions) (err error) {
	if files.IsDirectory(options.To) {
		if options.Strict {
			err = fmt.Errorf("%s already exists", options.To)
			return
		}
		if !options.Confirm(fmt.Sprintf("%s already exists. Remove?", options.To)) {
			err = fmt.Errorf("%s already exists", options.To)
			return
		}
		if err = os.RemoveAll(options.To); err != nil {
			return
		}
	}
	if embeds.IsDirectory(options.Efs, options.From) {
		var entries []string
		if entries, err = embeds.ReadDirectory(options.Efs, options.From); err != nil {
			return
		}
		for _, entry := range entries {
			if os.Getenv("DEBUG") == "1" {
				options.Info(fmt.Sprintf("embedded file: %s", entry))
			}
			if options.Ignore != nil {
				var ignored bool
				for _, ignore := range options.Ignore {
					ignored = strings.HasPrefix(entry, ignore)
					if ignored {
						break
					}
				}
				if ignored {
					continue
				}
			}
			name := filepath.Join(
				options.To,
				strings.ReplaceAll(
					strings.TrimPrefix(entry, options.From),
					"/",
					string(filepath.Separator),
				),
			)
			if err = embeds.CopyFile(options.Efs, entry, name); err != nil {
				return
			}
		}
	} else if embeds.IsFile(options.Efs, options.From) {
		if err = embeds.CopyFile(options.Efs, options.From, options.To); err != nil {
			return
		}
	} else {
		err = fmt.Errorf("%s not found", options.From)
		return
	}
	options.Success(fmt.Sprintf("%s created", options.To))
	return
}
