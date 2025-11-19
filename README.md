# Cropper23

Cropper23 is a fast, parallelized Go tool that automatically centers and crops images to 2:3 or 3:2 proportions. This tool processes all images inside a directory, automatically cropping them to either 3:2 (landscape) or 2:3 (portrait) proportions.
Cropping is always centered, ensuring that important content remains in the middle of the frame.

The program uses parallel processing (worker pool based on CPU count) for high-performance batch image processing. It supports `.jpg` `.jpeg` `.png` and `.webp`.

## Requirements

- Go 1.25+
- A directory containing images

## Installation

First install the required dependency:
```bash
go get github.com/disintegration/imaging
```

Then build the program:
```bash
go build -o cropper23
```

## Usage

Run the tool providing the input directory and output directory:
```bash
./cropper23 <input_dir> <output_dir>
```

Example:
```bash
./cropper23 ./photos ./processed
```
