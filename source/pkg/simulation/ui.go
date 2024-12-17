package simulation

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"image/color"
)

var idle = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 255, A: 180})
var hover = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 255, A: 220})
var pressed = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 255, A: 255})

var idleBackground = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 0, A: 180})
var hoverBackground = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 0, A: 220})

func loadFont(size float64) (font.Face, error) {
	ttfFont, err := truetype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}

	return truetype.NewFace(ttfFont, &truetype.Options{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	}), nil
}

func newPauseButton(sim *Simulation) *widget.Button {
	button := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionEnd,
			}),
		),

		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:    idle,
			Hover:   hover,
			Pressed: pressed,
		}),

		widget.ButtonOpts.TextPadding(widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			sim.Paused = !sim.Paused
		}),
	)

	return button
}

func newTPSSlider(sim *Simulation) *widget.Slider {
	slider := widget.NewSlider(
		widget.SliderOpts.Direction(widget.DirectionHorizontal),
		widget.SliderOpts.MinMax(3, 50),

		widget.SliderOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
			widget.WidgetOpts.MinSize(200, 6),
		),
		widget.SliderOpts.Images(
			&widget.SliderTrackImage{
				Idle:  idleBackground,
				Hover: hoverBackground,
			},
			&widget.ButtonImage{
				Idle:    idle,
				Hover:   hover,
				Pressed: pressed,
			},
		),
		widget.SliderOpts.FixedHandleSize(6),
		widget.SliderOpts.TrackOffset(0),
		widget.SliderOpts.PageSizeFunc(func() int {
			return 1
		}),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			sim.TPS = args.Current
		}),
	)

	return slider
}

type AgentChoice struct {
	id string
}

func BuildUI(sim *Simulation) *ebitenui.UI {
	rootContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.GridLayoutOpts.Spacing(10, 10),
			widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{true}))),
	)

	leftContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.GridLayoutOpts.Spacing(10, 10),
			widget.GridLayoutOpts.Stretch([]bool{false}, []bool{true, false}))),
	)

	buttonContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout()),
	)

	pauseButton := newPauseButton(sim)
	buttonContainer.AddChild(pauseButton)

	leftContainer.AddChild(buttonContainer)

	tpsSlider := newTPSSlider(sim)
	tpsSlider.Current = sim.TPS
	leftContainer.AddChild(tpsSlider)

	rightContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.GridLayoutOpts.Spacing(10, 10),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true, false}))),
	)

	rootContainer.AddChild(leftContainer)
	rootContainer.AddChild(rightContainer)

	rootContainer.BackgroundImage = image.NewNineSliceColor(color.RGBA{})

	ui := ebitenui.UI{
		Container: rootContainer,
	}

	return &ui
}
