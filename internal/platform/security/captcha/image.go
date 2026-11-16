// Package captcha renders a four-character challenge without exposing its answer in image metadata.
package captcha

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/big"
)

const Alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

var glyphs = map[byte][7]byte{
	'2': {14, 17, 1, 2, 4, 8, 31}, '3': {30, 1, 1, 14, 1, 1, 30}, '4': {2, 6, 10, 18, 31, 2, 2}, '5': {31, 16, 16, 30, 1, 1, 30}, '6': {14, 16, 16, 30, 17, 17, 14}, '7': {31, 1, 2, 4, 8, 8, 8}, '8': {14, 17, 17, 14, 17, 17, 14}, '9': {14, 17, 17, 15, 1, 1, 14},
	'A': {14, 17, 17, 31, 17, 17, 17}, 'B': {30, 17, 17, 30, 17, 17, 30}, 'C': {14, 17, 16, 16, 16, 17, 14}, 'D': {30, 17, 17, 17, 17, 17, 30}, 'E': {31, 16, 16, 30, 16, 16, 31}, 'F': {31, 16, 16, 30, 16, 16, 16}, 'G': {14, 17, 16, 23, 17, 17, 15}, 'H': {17, 17, 17, 31, 17, 17, 17}, 'J': {7, 2, 2, 2, 2, 18, 12}, 'K': {17, 18, 20, 24, 20, 18, 17}, 'L': {16, 16, 16, 16, 16, 16, 31}, 'M': {17, 27, 21, 21, 17, 17, 17}, 'N': {17, 25, 21, 19, 17, 17, 17}, 'P': {30, 17, 17, 30, 16, 16, 16}, 'Q': {14, 17, 17, 17, 21, 18, 13}, 'R': {30, 17, 17, 30, 20, 18, 17}, 'S': {15, 16, 16, 14, 1, 1, 30}, 'T': {31, 4, 4, 4, 4, 4, 4}, 'U': {17, 17, 17, 17, 17, 17, 14}, 'V': {17, 17, 17, 17, 17, 10, 4}, 'W': {17, 17, 17, 21, 21, 21, 10}, 'X': {17, 17, 10, 4, 10, 17, 17}, 'Y': {17, 17, 10, 4, 4, 4, 4}, 'Z': {31, 1, 2, 4, 8, 16, 31},
}

func Generate() (string, []byte, error) {
	random := func(n int) (int, error) {
		v, e := rand.Int(rand.Reader, big.NewInt(int64(n)))
		if e != nil {
			return 0, e
		}
		return int(v.Int64()), nil
	}
	img := image.NewRGBA(image.Rect(0, 0, 180, 60))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{245, 247, 250, 255}}, image.Point{}, draw.Src)
	answer := make([]byte, 4)
	for i := range answer {
		idx, err := random(len(Alphabet))
		if err != nil {
			return "", nil, err
		}
		answer[i] = Alphabet[idx]
		jitter, err := random(9)
		if err != nil {
			return "", nil, err
		}
		for y, row := range glyphs[answer[i]] {
			for x := 0; x < 5; x++ {
				if row&(1<<uint(4-x)) != 0 {
					rect := image.Rect(12+i*42+x*5, 10+jitter+y*5, 17+i*42+x*5, 15+jitter+y*5)
					draw.Draw(img, rect, &image.Uniform{color.RGBA{25, 45, 90, 255}}, image.Point{}, draw.Src)
				}
			}
		}
	}
	for i := 0; i < 140; i++ {
		x, err := random(180)
		if err != nil {
			return "", nil, err
		}
		y, err := random(60)
		if err != nil {
			return "", nil, err
		}
		img.Set(x, y, color.RGBA{100, 130, 150, 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return "", nil, err
	}
	return string(answer), b.Bytes(), nil
}
