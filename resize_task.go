package main

import (
	"image"

	"github.com/disintegration/imaging"
)

type ResizeTask struct {
	inputPath  string
	outputPath string
}

func (t *ResizeTask) Process() error {
	img, err := imaging.Open(t.inputPath)
	if err != nil {
		return err
	}

	w := img.Bounds().Dx()
	h := img.Bounds().Dy()

	var targetRatio float64
	if h > w {
		targetRatio = 2.0 / 3.0
	} else {
		targetRatio = 3.0 / 2.0
	}

	cropped := t.cropToRatio(img, targetRatio)
	if err = imaging.Save(cropped, t.outputPath); err != nil {
		return err
	}

	return nil
}

func (t *ResizeTask) cropToRatio(img image.Image, targetRatio float64) image.Image {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	currentRatio := float64(w) / float64(h)

	var newW, newH int
	if currentRatio > targetRatio {
		newW = int(float64(h) * targetRatio)
		newH = h
	} else {
		newW = w
		newH = int(float64(w) / targetRatio)
	}

	return imaging.CropCenter(img, newW, newH)
}
