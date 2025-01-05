package simulation

import (
	"bytes"
	"fmt"
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"image/color"
	"log"
	"slices"
	"strconv"
	"strings"
)

var transparent = image.NewNineSliceColor(color.RGBA{R: 0, G: 0, B: 0, A: 0})

var idle = image.NewNineSliceColor(color.RGBA{R: 238, G: 189, B: 138, A: 220})
var hover = image.NewNineSliceColor(color.RGBA{R: 218, G: 159, B: 108, A: 220})
var pressed = image.NewNineSliceColor(color.RGBA{R: 201, G: 139, B: 92, A: 220})

var idleBackground = image.NewNineSliceColor(color.RGBA{R: 27, G: 34, B: 54, A: 180})
var hoverBackground = image.NewNineSliceColor(color.RGBA{R: 27, G: 34, B: 54, A: 220})

func loadFont(size float64) *text.GoTextFace {
	s, err := text.NewGoTextFaceSource(
		bytes.NewReader(
			fonts.PressStart2P_ttf,
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size}
}

func newPauseButton(sim *Simulation) *widget.Button {
	face := loadFont(20)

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

		widget.ButtonOpts.Text("Pause", face, &widget.ButtonTextColor{
			Idle: color.RGBA{R: 27, G: 34, B: 54, A: 255},
		}),

		widget.ButtonOpts.TextPadding(widget.Insets{
			Left:   20,
			Right:  20,
			Top:    4,
			Bottom: 4,
		}),

		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			sim.Paused = !sim.Paused
		}),
	)

	return button
}

func newDebugButton(sim *Simulation) *widget.Button {
	face := loadFont(20)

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

		widget.ButtonOpts.Text("Path", face, &widget.ButtonTextColor{
			Idle: color.RGBA{R: 27, G: 34, B: 54, A: 255},
		}),

		widget.ButtonOpts.TextPadding(widget.Insets{
			Left:   30,
			Right:  30,
			Top:    4,
			Bottom: 4,
		}),

		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			sim.Debug = !sim.Debug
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
			widget.WidgetOpts.MinSize(200, 28),
		),
		widget.SliderOpts.Images(
			&widget.SliderTrackImage{
				Idle: transparent,
			},
			&widget.ButtonImage{
				Idle:    idleBackground,
				Hover:   hoverBackground,
				Pressed: image.NewNineSliceColor(color.RGBA{R: 17, G: 24, B: 44, A: 255}),
			},
		),
		widget.SliderOpts.FixedHandleSize(28),
		widget.SliderOpts.TrackOffset(5),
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

func makeAgentList(sim *Simulation) []any {
	var agents []any
	for _, agent := range sim.Board.AgentManager.Agents {
		agents = append(agents, AgentChoice{id: fmt.Sprintf("%s", agent.ID)})
	}

	slices.SortFunc(agents, func(i, j any) int {
		iId, _ := strconv.Atoi(strings.Split(i.(AgentChoice).id, "-")[1])
		jId, _ := strconv.Atoi(strings.Split(j.(AgentChoice).id, "-")[1])
		if iId < jId {
			return -1
		} else if iId > jId {
			return 1
		} else {
			return 0
		}
	})

	return agents
}

func newAgentChoice(sim *Simulation) *widget.List {
	face := loadFont(20)

	agents := makeAgentList(sim)

	padding := widget.NewInsetsSimple(1)
	padding.Right = 10
	padding.Bottom = 50

	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(150, 0),
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionEnd,
				StretchVertical:    false,
			}),
		)),
		widget.ListOpts.Entries(agents),
		widget.ListOpts.ScrollContainerOpts(
			widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
				Idle:     transparent,
				Disabled: idleBackground,
				Mask:     idleBackground,
			}),
			widget.ScrollContainerOpts.Padding(padding),
		),
		widget.ListOpts.SliderOpts(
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
			widget.SliderOpts.MinHandleSize(5),
			widget.SliderOpts.TrackPadding(widget.NewInsetsSimple(2))),
		widget.ListOpts.HideHorizontalSlider(),
		widget.ListOpts.EntryFontFace(face),
		widget.ListOpts.EntryColor(&widget.ListEntryColor{
			Selected:                   color.RGBA{R: 0, G: 0, B: 0, A: 255},
			Unselected:                 color.RGBA{R: 100, G: 100, B: 100, A: 255},
			FocusedBackground:          color.RGBA{R: 27, G: 34, B: 54, A: 220},
			DisabledUnselected:         color.RGBA{R: 255, G: 255, B: 255, A: 180},
			DisabledSelected:           color.RGBA{R: 255, G: 255, B: 255, A: 220},
			DisabledSelectedBackground: color.RGBA{R: 0, G: 0, B: 255, A: 200},
		}),
		widget.ListOpts.EntryLabelFunc(func(e interface{}) string {
			return e.(AgentChoice).id
		}),
		widget.ListOpts.EntryTextPadding(widget.NewInsetsSimple(5)),
		widget.ListOpts.EntryTextPosition(widget.TextPositionStart, widget.TextPositionCenter),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			sim.SelectedAgent = args.Entry.(AgentChoice).id
		}),
	)

	return list
}

func makeAgentDetails() *widget.TextArea {
	face := loadFont(14)

	padding := widget.NewInsetsSimple(1)
	padding.Top = 1

	textarea := widget.NewTextArea(
		widget.TextAreaOpts.ContainerOpts(
			widget.ContainerOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{
					Position:  widget.RowLayoutPositionCenter,
					MaxWidth:  200,
					MaxHeight: 100,
				}),
				widget.WidgetOpts.MinSize(150, 200),
			),
		),
		widget.TextAreaOpts.ControlWidgetSpacing(1),
		widget.TextAreaOpts.ProcessBBCode(true),
		widget.TextAreaOpts.FontColor(color.RGBA{R: 0, G: 0, B: 0, A: 255}),
		widget.TextAreaOpts.FontFace(face),
		widget.TextAreaOpts.Text("Select an agent"),
		widget.TextAreaOpts.ShowVerticalScrollbar(),
		widget.TextAreaOpts.TextPadding(padding),
		widget.TextAreaOpts.ScrollContainerOpts(
			widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
				Idle: transparent,
				Mask: idleBackground,
			}),
		),
		widget.TextAreaOpts.SliderOpts(
			widget.SliderOpts.Images(
				&widget.SliderTrackImage{
					Idle:  transparent,
					Hover: transparent,
				},
				&widget.ButtonImage{
					Idle:    transparent,
					Hover:   transparent,
					Pressed: transparent,
				},
			),
		),
	)

	return textarea
}

func BuildUI(sim *Simulation) (*ebitenui.UI, *widget.List, *widget.TextArea) {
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

	paddingLeftB := widget.NewInsetsSimple(1)
	paddingLeftB.Top = 6
	paddingLeftB.Left = 22

	buttonContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(20),
			widget.RowLayoutOpts.Padding(paddingLeftB)),
		),
	)

	pauseButton := newPauseButton(sim)
	buttonContainer.AddChild(pauseButton)

	debugButton := newDebugButton(sim)
	buttonContainer.AddChild(debugButton)

	leftContainer.AddChild(buttonContainer)

	tpsSlider := newTPSSlider(sim)
	tpsSlider.Current = sim.TPS
	leftContainer.AddChild(tpsSlider)

	paddingRightC := widget.NewInsetsSimple(1)
	paddingRightC.Top = 20
	paddingRightC.Right = 30
	paddingRightC.Bottom = 10

	rightContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Padding(paddingRightC),
			widget.GridLayoutOpts.Spacing(10, 130),
			widget.GridLayoutOpts.Stretch([]bool{false}, []bool{true, false}))),
	)

	agentChoice := newAgentChoice(sim)
	rightContainer.AddChild(agentChoice)

	agentDetails := makeAgentDetails()
	rightContainer.AddChild(agentDetails)

	rootContainer.AddChild(leftContainer)
	rootContainer.AddChild(rightContainer)

	rootContainer.BackgroundImage = image.NewNineSliceColor(color.RGBA{})

	ui := ebitenui.UI{
		Container: rootContainer,
	}

	return &ui, agentChoice, agentDetails
}
