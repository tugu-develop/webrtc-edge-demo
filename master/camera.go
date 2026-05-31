package main

// 映像ソースの選択:
//   CAMERA_DEVICE="" (デフォルト): カラーバーのテストパターンを生成（カメラ不要）
//   CAMERA_DEVICE=/dev/video0    : 実カメラ（Linux V4L2）を使用
//
// 実カメラを使う場合は以下のimportのコメントを外す:
//   _ "github.com/pion/mediadevices/pkg/driver/camera"
//
// libvpxのインストール:
//   Ubuntu/Jetson: sudo apt-get install libvpx-dev
//   macOS:         brew install libvpx

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"time"

	"github.com/pion/mediadevices"
	"github.com/pion/mediadevices/pkg/codec/vpx"
	"github.com/pion/mediadevices/pkg/driver"
	"github.com/pion/mediadevices/pkg/frame"
	"github.com/pion/mediadevices/pkg/io/video"
	"github.com/pion/mediadevices/pkg/prop"
)

const virtualDeviceLabel = "virtual-test-pattern"

func init() {
	driver.GetManager().Register(
		&virtualCam{},
		driver.Info{
			Label:      virtualDeviceLabel,
			DeviceType: driver.Camera,
		},
	)
	log.Println("[Camera] Virtual test pattern driver registered")
}

// virtualCam はカメラなしでテストパターンを生成するドライバー
type virtualCam struct{}

func (v *virtualCam) Open() error  { return nil }
func (v *virtualCam) Close() error { return nil }

func (v *virtualCam) Properties() []prop.Media {
	return []prop.Media{{
		Video: prop.Video{
			Width:       1280,
			Height:      720,
			FrameRate:   30,
			FrameFormat: frame.FormatRGBA,
		},
	}}
}

func (v *virtualCam) VideoRecord(p prop.Media) (video.Reader, error) {
	start := time.Now()
	return video.ReaderFunc(func() (image.Image, func(), error) {
		elapsed := time.Since(start)
		fps := float64(p.Video.FrameRate)
		if fps <= 0 {
			fps = 30
		}
		frameIdx := int(elapsed.Seconds() * fps)

		img := generateColorBars(p.Video.Width, p.Video.Height, frameIdx)

		// フレームレートに合わせてスリープ
		nextFrame := time.Duration(float64(frameIdx+1) / fps * float64(time.Second))
		if sleep := nextFrame - elapsed; sleep > 0 {
			time.Sleep(sleep)
		}
		return img, func() {}, nil
	}), nil
}

var barColors = []color.RGBA{
	{R: 255, G: 255, B: 255, A: 255}, // White
	{R: 255, G: 255, B: 0, A: 255},   // Yellow
	{R: 0, G: 255, B: 255, A: 255},   // Cyan
	{R: 0, G: 255, B: 0, A: 255},     // Green
	{R: 255, G: 0, B: 255, A: 255},   // Magenta
	{R: 255, G: 0, B: 0, A: 255},     // Red
	{R: 0, G: 0, B: 255, A: 255},     // Blue
}

func generateColorBars(width, height, frameIdx int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	n := len(barColors)
	shift := (frameIdx / 30) % n // 1秒ごとに色をシフト
	barW := width / n
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ci := (x/barW + shift) % n
			img.SetRGBA(x, y, barColors[ci])
		}
	}
	return img
}

// NewCameraStream は映像ストリームを作成して返す。
// deviceID が空文字の場合はテストパターンを使用する。
// deviceID が "/dev/video0" 等の場合は実カメラを使用する（V4L2ドライバーのimportが必要）。
func NewCameraStream(deviceID string) (mediadevices.MediaStream, *mediadevices.CodecSelector, error) {
	vpxParams, err := vpx.NewVP8Params()
	if err != nil {
		return nil, nil, fmt.Errorf("vp8 params: %w", err)
	}
	vpxParams.BitRate = 1_000_000
	vpxParams.KeyFrameInterval = 30

	codecSelector := mediadevices.NewCodecSelector(
		mediadevices.WithVideoEncoders(&vpxParams),
	)

	deviceLabel := virtualDeviceLabel
	if deviceID != "" {
		deviceLabel = deviceID
	}

	stream, err := mediadevices.GetUserMedia(mediadevices.MediaStreamConstraints{
		Video: func(c *mediadevices.MediaTrackConstraints) {
			c.DeviceID = prop.String(deviceLabel)
			c.Width = prop.Int(1280)
			c.Height = prop.Int(720)
			c.FrameRate = prop.Float(30)
		},
		Codec: codecSelector,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("get user media: %w", err)
	}

	if deviceID != "" {
		log.Printf("[Camera] Using device: %s", deviceID)
	} else {
		log.Println("[Camera] Using virtual test pattern (1280x720 @ 30fps, color bars)")
	}
	return stream, codecSelector, nil
}
