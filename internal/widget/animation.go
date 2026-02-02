package widget

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// AnimationWidget displays procedural animations
type AnimationWidget struct {
	BaseWidget
	animationType string
	speed         time.Duration
	state         animationState
	mu            sync.Mutex
	lastFrame     time.Time
	rng           *rand.Rand
}

// animationState holds the current state for animations
type animationState struct {
	// Matrix animation
	streams []matrixStream

	// Snow animation
	flakes []snowflake

	// Snake animation
	snake []point
	dir   int

	// Sparkle animation
	sparkles []sparkle

	// Pong animation
	ball       pongBall
	leftPaddle  pongPaddle
	rightPaddle pongPaddle

	// General
	initialized bool
	frame       int
}

type matrixStream struct {
	col    int
	row    float64
	speed  float64
	length int
	chars  []rune
	active bool
}

type snowflake struct {
	col   float64
	row   float64
	speed float64
	char  rune
}

type point struct {
	row, col int
}

type sparkle struct {
	row, col int
	char     rune
	life     int
}

type pongBall struct {
	row, col   float64
	velRow     float64
	velCol     float64
}

type pongPaddle struct {
	row    int
	height int
}

// NewAnimationWidget creates an animation widget
func NewAnimationWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &AnimationWidget{
		BaseWidget:    NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		animationType: "matrix",
		speed:         100 * time.Millisecond,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
		lastFrame:     time.Now(),
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	return w, nil
}

// Configure sets up the animation widget
func (a *AnimationWidget) Configure(config map[string]interface{}) error {
	a.animationType = GetString(config, "animation", "matrix")

	speedMs := GetInt(config, "speed_ms", 100)
	a.speed = time.Duration(speedMs) * time.Millisecond
	a.SetRefreshInterval(a.speed)

	return nil
}

// Render draws the current animation frame
func (a *AnimationWidget) Render(ctx context.Context, buf *display.Buffer) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	row, col, width, height := a.Position()

	// Initialize state if needed
	if !a.state.initialized {
		a.initState(width, height)
	}

	// Check if enough time has passed for next frame
	if time.Since(a.lastFrame) >= a.speed {
		a.updateState(width, height)
		a.lastFrame = time.Now()
		a.state.frame++
	}

	// Render based on animation type
	switch a.animationType {
	case "matrix":
		a.renderMatrix(buf, row, col, width, height)
	case "snow":
		a.renderSnow(buf, row, col, width, height)
	case "snake":
		a.renderSnake(buf, row, col, width, height)
	case "sparkle":
		a.renderSparkle(buf, row, col, width, height)
	case "rain":
		a.renderRain(buf, row, col, width, height)
	case "pong":
		a.renderPong(buf, row, col, width, height)
	}

	return nil
}

// initState initializes animation state
func (a *AnimationWidget) initState(width, height int) {
	switch a.animationType {
	case "matrix":
		a.state.streams = make([]matrixStream, 0)

	case "snow":
		a.state.flakes = make([]snowflake, 0)

	case "snake":
		// Start snake in the middle
		startRow := height / 2
		startCol := width / 2
		a.state.snake = []point{{startRow, startCol}}
		for i := 1; i < 5; i++ {
			a.state.snake = append(a.state.snake, point{startRow, startCol - i})
		}
		a.state.dir = 0 // right

	case "sparkle":
		a.state.sparkles = make([]sparkle, 0)

	case "rain":
		a.state.streams = make([]matrixStream, 0)

	case "pong":
		// Start ball in center with random direction
		a.state.ball = pongBall{
			row:    float64(height) / 2,
			col:    float64(width) / 2,
			velRow: 0.3 * (float64(a.rng.Intn(2))*2 - 1), // -0.3 or 0.3
			velCol: 0.5 * (float64(a.rng.Intn(2))*2 - 1), // -0.5 or 0.5
		}
		paddleHeight := height - 1
		if paddleHeight < 1 {
			paddleHeight = 1
		}
		a.state.leftPaddle = pongPaddle{row: height/2 - paddleHeight/2, height: paddleHeight}
		a.state.rightPaddle = pongPaddle{row: height/2 - paddleHeight/2, height: paddleHeight}
	}

	a.state.initialized = true
}

// updateState advances the animation by one frame
func (a *AnimationWidget) updateState(width, height int) {
	switch a.animationType {
	case "matrix":
		a.updateMatrix(width, height)
	case "snow":
		a.updateSnow(width, height)
	case "snake":
		a.updateSnake(width, height)
	case "sparkle":
		a.updateSparkle(width, height)
	case "rain":
		a.updateRain(width, height)
	case "pong":
		a.updatePong(width, height)
	}
}

// Matrix animation - falling characters
var matrixChars = []rune("abcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*")

func (a *AnimationWidget) updateMatrix(width, height int) {
	// Spawn new streams randomly
	if a.rng.Float64() < 0.3 {
		col := a.rng.Intn(width)
		// Check if column already has an active stream near the top
		hasStream := false
		for _, s := range a.state.streams {
			if s.col == col && s.row < float64(height)/2 {
				hasStream = true
				break
			}
		}
		if !hasStream {
			length := 3 + a.rng.Intn(height)
			chars := make([]rune, length)
			for i := range chars {
				chars[i] = matrixChars[a.rng.Intn(len(matrixChars))]
			}
			a.state.streams = append(a.state.streams, matrixStream{
				col:    col,
				row:    0,
				speed:  0.3 + a.rng.Float64()*0.5,
				length: length,
				chars:  chars,
				active: true,
			})
		}
	}

	// Update streams
	activeStreams := make([]matrixStream, 0)
	for i := range a.state.streams {
		s := &a.state.streams[i]
		s.row += s.speed

		// Randomly change a character
		if a.rng.Float64() < 0.1 && len(s.chars) > 0 {
			idx := a.rng.Intn(len(s.chars))
			s.chars[idx] = matrixChars[a.rng.Intn(len(matrixChars))]
		}

		// Keep if still visible
		if int(s.row)-s.length < height {
			activeStreams = append(activeStreams, *s)
		}
	}
	a.state.streams = activeStreams
}

func (a *AnimationWidget) renderMatrix(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area first
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw streams
	for _, s := range a.state.streams {
		for i, ch := range s.chars {
			r := int(s.row) - i
			if r >= 0 && r < height {
				buf.WriteAt(startRow+r, startCol+s.col, string(ch))
			}
		}
	}
}

// Snow animation - falling snowflakes
var snowChars = []rune("*.*+")

func (a *AnimationWidget) updateSnow(width, height int) {
	// Spawn new flakes
	if a.rng.Float64() < 0.3 {
		a.state.flakes = append(a.state.flakes, snowflake{
			col:   float64(a.rng.Intn(width)),
			row:   0,
			speed: 0.2 + a.rng.Float64()*0.3,
			char:  snowChars[a.rng.Intn(len(snowChars))],
		})
	}

	// Update flakes
	activeFlakes := make([]snowflake, 0)
	for i := range a.state.flakes {
		f := &a.state.flakes[i]
		f.row += f.speed
		// Drift slightly
		f.col += (a.rng.Float64() - 0.5) * 0.3

		if int(f.row) < height && f.col >= 0 && f.col < float64(width) {
			activeFlakes = append(activeFlakes, *f)
		}
	}
	a.state.flakes = activeFlakes
}

func (a *AnimationWidget) renderSnow(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw flakes
	for _, f := range a.state.flakes {
		r := int(f.row)
		c := int(f.col)
		if r >= 0 && r < height && c >= 0 && c < width {
			buf.WriteAt(startRow+r, startCol+c, string(f.char))
		}
	}
}

// Snake animation
func (a *AnimationWidget) updateSnake(width, height int) {
	if len(a.state.snake) == 0 {
		return
	}

	head := a.state.snake[0]

	// Occasionally change direction
	if a.rng.Float64() < 0.2 {
		a.state.dir = (a.state.dir + 1 + a.rng.Intn(3)) % 4
	}

	// Calculate new head position
	var newHead point
	switch a.state.dir {
	case 0: // right
		newHead = point{head.row, head.col + 1}
	case 1: // down
		newHead = point{head.row + 1, head.col}
	case 2: // left
		newHead = point{head.row, head.col - 1}
	case 3: // up
		newHead = point{head.row - 1, head.col}
	}

	// Wrap around edges
	if newHead.col >= width {
		newHead.col = 0
	} else if newHead.col < 0 {
		newHead.col = width - 1
	}
	if newHead.row >= height {
		newHead.row = 0
	} else if newHead.row < 0 {
		newHead.row = height - 1
	}

	// Move snake
	newSnake := []point{newHead}
	newSnake = append(newSnake, a.state.snake[:len(a.state.snake)-1]...)
	a.state.snake = newSnake
}

func (a *AnimationWidget) renderSnake(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw snake
	for i, p := range a.state.snake {
		char := "o"
		if i == 0 {
			char = "@" // head
		}
		buf.WriteAt(startRow+p.row, startCol+p.col, char)
	}
}

// Sparkle animation - random characters appearing
var sparkleChars = []rune("*+.oO@#")

func (a *AnimationWidget) updateSparkle(width, height int) {
	// Spawn new sparkles
	if a.rng.Float64() < 0.4 {
		a.state.sparkles = append(a.state.sparkles, sparkle{
			row:  a.rng.Intn(height),
			col:  a.rng.Intn(width),
			char: sparkleChars[a.rng.Intn(len(sparkleChars))],
			life: 2 + a.rng.Intn(5),
		})
	}

	// Update sparkles
	activeSparkles := make([]sparkle, 0)
	for i := range a.state.sparkles {
		s := &a.state.sparkles[i]
		s.life--
		if s.life > 0 {
			activeSparkles = append(activeSparkles, *s)
		}
	}
	a.state.sparkles = activeSparkles
}

func (a *AnimationWidget) renderSparkle(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw sparkles
	for _, s := range a.state.sparkles {
		buf.WriteAt(startRow+s.row, startCol+s.col, string(s.char))
	}
}

// Rain animation - simple vertical lines
func (a *AnimationWidget) updateRain(width, height int) {
	// Spawn new drops
	if a.rng.Float64() < 0.5 {
		col := a.rng.Intn(width)
		a.state.streams = append(a.state.streams, matrixStream{
			col:    col,
			row:    0,
			speed:  0.5 + a.rng.Float64()*0.5,
			length: 1,
			active: true,
		})
	}

	// Update drops
	activeStreams := make([]matrixStream, 0)
	for i := range a.state.streams {
		s := &a.state.streams[i]
		s.row += s.speed
		if int(s.row) < height {
			activeStreams = append(activeStreams, *s)
		}
	}
	a.state.streams = activeStreams
}

func (a *AnimationWidget) renderRain(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw drops
	for _, s := range a.state.streams {
		r := int(s.row)
		if r >= 0 && r < height {
			buf.WriteAt(startRow+r, startCol+s.col, "|")
		}
	}
}

// Pong animation - bouncing ball with paddles
func (a *AnimationWidget) updatePong(width, height int) {
	ball := &a.state.ball

	// Move ball
	ball.row += ball.velRow
	ball.col += ball.velCol

	// Bounce off top and bottom
	if ball.row <= 0 {
		ball.row = 0
		ball.velRow = -ball.velRow
	} else if ball.row >= float64(height-1) {
		ball.row = float64(height - 1)
		ball.velRow = -ball.velRow
	}

	// AI paddle movement - follow the ball with some lag
	leftTarget := int(ball.row) - a.state.leftPaddle.height/2
	rightTarget := int(ball.row) - a.state.rightPaddle.height/2

	// Left paddle
	if a.state.leftPaddle.row < leftTarget {
		a.state.leftPaddle.row++
	} else if a.state.leftPaddle.row > leftTarget {
		a.state.leftPaddle.row--
	}

	// Right paddle
	if a.state.rightPaddle.row < rightTarget {
		a.state.rightPaddle.row++
	} else if a.state.rightPaddle.row > rightTarget {
		a.state.rightPaddle.row--
	}

	// Clamp paddles to screen
	if a.state.leftPaddle.row < 0 {
		a.state.leftPaddle.row = 0
	}
	if a.state.leftPaddle.row+a.state.leftPaddle.height > height {
		a.state.leftPaddle.row = height - a.state.leftPaddle.height
	}
	if a.state.rightPaddle.row < 0 {
		a.state.rightPaddle.row = 0
	}
	if a.state.rightPaddle.row+a.state.rightPaddle.height > height {
		a.state.rightPaddle.row = height - a.state.rightPaddle.height
	}

	// Bounce off paddles (left side)
	if ball.col <= 1 {
		ballRow := int(ball.row)
		if ballRow >= a.state.leftPaddle.row && ballRow < a.state.leftPaddle.row+a.state.leftPaddle.height {
			ball.col = 1
			ball.velCol = -ball.velCol
			// Add some angle variation based on where it hit the paddle
			offset := (ball.row - float64(a.state.leftPaddle.row)) / float64(a.state.leftPaddle.height)
			ball.velRow = (offset - 0.5) * 0.6
		} else if ball.col <= 0 {
			// Ball passed paddle - reset to center
			ball.col = float64(width) / 2
			ball.row = float64(height) / 2
			ball.velCol = 0.5
			ball.velRow = 0.3 * (float64(a.rng.Intn(2))*2 - 1)
		}
	}

	// Bounce off paddles (right side)
	if ball.col >= float64(width-2) {
		ballRow := int(ball.row)
		if ballRow >= a.state.rightPaddle.row && ballRow < a.state.rightPaddle.row+a.state.rightPaddle.height {
			ball.col = float64(width - 2)
			ball.velCol = -ball.velCol
			offset := (ball.row - float64(a.state.rightPaddle.row)) / float64(a.state.rightPaddle.height)
			ball.velRow = (offset - 0.5) * 0.6
		} else if ball.col >= float64(width-1) {
			// Ball passed paddle - reset to center
			ball.col = float64(width) / 2
			ball.row = float64(height) / 2
			ball.velCol = -0.5
			ball.velRow = 0.3 * (float64(a.rng.Intn(2))*2 - 1)
		}
	}
}

func (a *AnimationWidget) renderPong(buf *display.Buffer, startRow, startCol, width, height int) {
	// Clear area
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			buf.WriteAt(startRow+r, startCol+c, " ")
		}
	}

	// Draw left paddle
	for i := 0; i < a.state.leftPaddle.height; i++ {
		r := a.state.leftPaddle.row + i
		if r >= 0 && r < height {
			buf.WriteAt(startRow+r, startCol, "|")
		}
	}

	// Draw right paddle
	for i := 0; i < a.state.rightPaddle.height; i++ {
		r := a.state.rightPaddle.row + i
		if r >= 0 && r < height {
			buf.WriteAt(startRow+r, startCol+width-1, "|")
		}
	}

	// Draw ball
	ballRow := int(a.state.ball.row)
	ballCol := int(a.state.ball.col)
	if ballRow >= 0 && ballRow < height && ballCol >= 0 && ballCol < width {
		buf.WriteAt(startRow+ballRow, startCol+ballCol, "O")
	}
}
