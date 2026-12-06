package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

func buildUnifiedShippingSingle(ctx context.Context, dir string, r ShippingRecord, read func(Photo) ([]byte, error), progress func(int), limits shippingExportLimits) (int64, int, int, error) {
	photos, warnings := prepareExportPhotos(ctx, r, read)
	if err := ctx.Err(); err != nil {
		return 0, 0, 0, err
	}
	total := 0
	for _, ph := range photos {
		total += len(ph.Data)
	}
	if total > limits.PhotoBytes {
		return 0, 0, 0, errors.New("한 수주 엑셀의 사진 용량 한도를 넘었습니다")
	}
	b := newExportBook("수주 통합")
	defer b.File.Close()
	b.detail(exportEntry{Record: r, Sheet: "수주 통합", Warnings: len(warnings)}, photos)
	b.File.SetActiveSheet(0)
	if err := b.save(filepath.Join(dir, "export.xlsx")); err != nil {
		return 0, 0, 0, err
	}
	st, err := os.Stat(filepath.Join(dir, "export.xlsx"))
	if err != nil {
		return 0, 0, 0, err
	}
	if progress != nil {
		progress(1)
	}
	return st.Size(), 1, len(warnings), nil
}
