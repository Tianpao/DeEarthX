package modloader

import "dex/backend/utils"

// Download progress is scoped to the current file or library batch, not Java's installer.
type downloadProgress struct {
	progress func(total, completed int, name string)
}

func (p *downloadProgress) SetProgress(fn func(total, completed int, name string)) {
	p.progress = fn
}

func (p *downloadProgress) download(url, path string, hash ...string) error {
	if p.progress != nil {
		p.progress(1, 0, path)
	}
	err := utils.NewDownloadClient().Download(url, path, hash...)
	if err == nil && p.progress != nil {
		p.progress(1, 1, path)
	}
	return err
}

func (p *downloadProgress) downloadFiles(items []utils.DownloadOption) error {
	return utils.WFastDownload(items, p.progress)
}
