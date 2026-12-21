package utils

import (
	"image"
	"math"
	"strings"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"
	"github.com/pkg/errors"
)

// ImageEdit changes the pixels of a loaded image before it is rotated and shown
type ImageEdit func(*image.NRGBA) *image.NRGBA

func CreateImageWidthTransform(source string, size int, scaleFactor float64, rotate bool, edit ...ImageEdit) (*gtk.Image, error) {
	scaleSize := int(math.Round(float64(size) * math.Max(scaleFactor, 0)))

	return CreateImage0(source, scaleSize, rotate, edit...)
}

func CreateImage(source string, size int) (*gtk.Image, error) {
	image, err := CreateImage0(source, size, false)
	if err == nil {
		return image, nil
	}
	return CreateImage0("image-missing", size, false)
}

// CreateButtonImage is CreateImage that also draws symbolic icons in the text
// color of the theme. As a plain pixbuf they keep the color of their file
func CreateButtonImage(source string, size int) (*gtk.Image, error) {
	if strings.Contains(source, "/") || !strings.HasSuffix(source, "-symbolic") {
		return CreateImage(source, size)
	}

	theme, err := gtk.IconThemeGetDefault()
	if err != nil || !theme.HasIcon(source) {
		return CreateImage(source, size)
	}

	image, err := gtk.ImageNew()
	if err != nil {
		return nil, err
	}

	image.SetFromIconName(source, gtk.ICON_SIZE_BUTTON)
	image.SetPixelSize(size)

	return image, nil
}

func CreateImage0(source string, size int, rotate bool, edit ...ImageEdit) (*gtk.Image, error) {
	var err error
	var pixbuf *gdk.Pixbuf

	image, err := gtk.ImageNew()
	if err != nil {
		return nil, err
	}

	scaleFactor := image.GetScaleFactor()
	physicalSize := size * scaleFactor

	if strings.Contains(source, "/") {
		pixbuf, err = gdk.PixbufNewFromFileAtSize(source, physicalSize, physicalSize)
	} else {
		theme, _ := gtk.IconThemeGetDefault()
		pixbuf, err = theme.LoadIcon(source, physicalSize, gtk.ICON_LOOKUP_FORCE_SIZE)
	}
	if err != nil {
		return nil, err
	}

	for _, e := range edit {
		pixbuf, err = editPixbuf(pixbuf, e)
		if err != nil {
			return nil, err
		}
	}

	if rotate {
		rotPixbuf, err := pixbuf.RotateSimple(gdk.PIXBUF_ROTATE_COUNTERCLOCKWISE)
		if err == nil {
			pixbuf = rotPixbuf
		}
	}

	surface, err := gdk.CairoSurfaceCreateFromPixbuf(pixbuf, scaleFactor, nil)
	if err != nil {
		return nil, err
	}

	image.SetFromSurface(surface)
	image.SetPixelSize(size)

	return image, nil
}

func editPixbuf(pixbuf *gdk.Pixbuf, edit ImageEdit) (*gdk.Pixbuf, error) {
	if !pixbuf.GetHasAlpha() {
		pixbuf = pixbuf.AddAlpha(false, 0, 0, 0)
	}

	source := image.NewNRGBA(image.Rect(0, 0, pixbuf.GetWidth(), pixbuf.GetHeight()))
	copyRows(source.Pix, source.Stride, pixbuf.GetPixels(), pixbuf.GetRowstride())

	result := edit(source)
	size := result.Bounds().Size()

	edited, err := gdk.PixbufNew(gdk.COLORSPACE_RGB, true, 8, size.X, size.Y)
	if err != nil {
		return nil, err
	}
	copyRows(edited.GetPixels(), edited.GetRowstride(), result.Pix, result.Stride)

	return edited, nil
}

func copyRows(dst []byte, dstStride int, src []byte, srcStride int) {
	row := min(dstStride, srcStride)
	for d, s := 0, 0; d < len(dst) && s < len(src); d, s = d+dstStride, s+srcStride {
		copy(dst[d:min(d+row, len(dst))], src[s:min(s+row, len(src))])
	}
}

func AddStyle(widget gtk.IWidget, style string) (*gtk.CssProvider, error) {
	provider, err := gtk.CssProviderNew()
	if err != nil {
		return nil, err
	}

	err = provider.LoadFromData(style)
	if err != nil {
		return nil, err
	}

	context, err := widget.ToWidget().GetStyleContext()
	if err != nil {
		return nil, err
	}

	context.AddProvider(provider, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)

	return provider, nil
}

// AddDefaultStyle adds a style that the style.css of a theme can override
func AddDefaultStyle(style string) error {
	provider, err := gtk.CssProviderNew()
	if err != nil {
		return err
	}

	if err := provider.LoadFromData(style); err != nil {
		return err
	}

	screen, err := gdk.ScreenGetDefault()
	if err != nil {
		return err
	}

	gtk.AddProviderForScreen(screen, provider, gtk.STYLE_PROVIDER_PRIORITY_SETTINGS)

	return nil
}

func AddCssProvider(cssFile string) error {
	cssProvider, err := gtk.CssProviderNew()
	if err != nil {
		return errors.Wrap(err, "failed to create CSS provider")
	}

	if err := cssProvider.LoadFromPath(cssFile); err != nil {
		return errors.Wrapf(err, "failed to load CSS from %q", cssFile)
	}

	screen, err := gdk.ScreenGetDefault()
	if err != nil {
		return errors.Wrap(err, "failed to get default screen")
	}

	gtk.AddProviderForScreen(
		screen, cssProvider,
		gtk.STYLE_PROVIDER_PRIORITY_APPLICATION,
	)

	return nil
}

func RemoveStyleProvider(widget *gtk.Box, provider *gtk.CssProvider) error {
	if provider == nil {
		return errors.New("provider is nil")
	}

	styleContext, err := widget.GetStyleContext()
	if err != nil {
		return err
	}

	styleContext.RemoveProvider(provider)
	return nil
}

func GetFirstAvailableImage(sources []string, fallback ...string) string {
	fallbackImg := "image-missing"
	if len(fallback) > 0 {
		fallbackImg = fallback[0]
	}

	theme, err := gtk.IconThemeGetDefault()
	if err != nil {
		return fallbackImg
	}

	for _, source := range sources {
		if strings.Contains(source, "/") && FileExists(source) {
			return source
		}

		if theme.HasIcon(source) {
			return source
		}
	}

	return fallbackImg
}

func SetCursorPointer(v *gtk.Widget) error {
	display, err := gdk.DisplayGetDefault()
	if err != nil {
		return err
	}

	pointer, _ := gdk.CursorNewFromName(display, "pointer")
	arrow, _ := gdk.CursorNewFromName(display, "default")

	v.Connect("enter-notify-event", func() {
		win, _ := v.GetWindow()
		if win != nil {
			win.SetCursor(pointer)
		}
	})

	v.Connect("leave-notify-event", func(_ interface{}, e *gdk.Event) {
		event := gdk.EventCrossingNewFromEvent(e)
		win, _ := v.GetWindow()

		if win != nil && event.Detail() != 2 {
			win.SetCursor(arrow)
		}
	})

	return nil
}

func SetAutoHover(v *gtk.Widget, context *gtk.StyleContext) {
	v.Connect("enter-notify-event", func() {
		context.AddClass("hover")
	})
	v.Connect("leave-notify-event", func(_ interface{}, e *gdk.Event) {
		event := gdk.EventCrossingNewFromEvent(e)
		isInWindow := event.Detail() == 3 || event.Detail() == 0

		if isInWindow {
			context.RemoveClass("hover")
		}
	})
}
