package analyzer

import (
	"fmt"
	"math"

	"github.com/ShadeWe/chess-analyze/internal/config"
	"github.com/ShadeWe/chess-analyze/internal/stockfish"
	"github.com/corentings/chess/v2"
	"github.com/fatih/color"
)

type Move struct {
	color *color.Color
	text  string
}

var moveRatingData = map[string]Move{
	"miss": {
		color: color.New(color.FgRed),
		text:  "Упущенная возможность",
	},
	"great": {
		color: color.New(color.FgHiBlue),
		text:  "Великолепный ход",
	},
	"best": {
		color: color.New(color.FgHiGreen),
		text:  "Лучший ход",
	},
	"excellent": {
		color: color.New(color.FgGreen),
		text:  "Отличный ход",
	},
	"good": {
		color: color.New(color.FgGreen),
		text:  "Хороший ход",
	},
	"inaccuracy": {
		color: color.New(color.FgYellow),
		text:  "Неточность",
	},
	"mistake": {
		color: color.New(color.FgHiRed),
		text:  "Ошибка",
	},
	"blunder": {
		color: color.New(color.FgRed),
		text:  "Зевок",
	},
}

type Analyzer struct {
	cfg       config.Config
	stockfish *stockfish.Stockfish
}

func NewAnalyzer(cfg config.Config, stockfish *stockfish.Stockfish) *Analyzer {
	return &Analyzer{
		cfg:       cfg,
		stockfish: stockfish,
	}
}

func (a *Analyzer) Analyze(game *chess.Game) {
	moves := game.Moves()
	positions := game.Positions()

	for i, move := range moves {
		positionBefore := positions[i]
		positionAfter := positions[i+1]

		before, err := a.stockfish.EvaluatePosition(positionBefore, a.cfg.Stockfish.Depth)
		if err != nil {
			fmt.Printf("Score calculation error before move: %v\n", err)
			continue
		}

		var after stockfish.Evaluation
		if len(positionAfter.ValidMoves()) > 0 {
			after, err = a.stockfish.EvaluatePosition(positionAfter, a.cfg.Stockfish.Depth)
			if err != nil {
				fmt.Printf("Score calculation error after move: %v\n", err)
				continue
			}
		}

		loss := math.Max(before.Share+after.Share-100.0, 0)

		moveQuality := classify(move, before, after, loss)

		evalAfter := evalToWhite(after.Share, positionAfter.Turn())

		playedMoveSAN := (chess.AlgebraicNotation{}).Encode(positionBefore, move)

		printPosition(
			i+1,
			positionBefore.Turn().Name(),
			playedMoveSAN,
			formatEval(evalAfter, after.Mate),
			loss,
			moveQuality)
	}
}

func classify(move *chess.Move, before, after stockfish.Evaluation, loss float64) string {

	isBest := before.BestMove != "" && move.String() == before.BestMove

	if before.Mate > 0 && after.Mate <= 0 && !isBest {
		return "miss"
	}

	if !isBest && before.Share >= 95 && loss >= 10 {
		return "miss"
	}

	if isBest && after.Mate < 0 {
		return "great"
	}

	if isBest || loss <= 0.1 {
		return "best"
	}

	switch {
	case loss <= 2.5:
		return "excellent"

	case loss <= 5:
		return "good"

	case loss <= 10:
		return "inaccuracy"

	case loss <= 20:
		return "mistake"

	default:
		return "blunder"
	}

}

func printPosition(moveNum int, turnName, move, eval string, loss float64, quality string) {
	moveData := moveRatingData[quality]
	fmt.Printf("%s  %s  %s  │ %8s │ Потеря: %5.1f%% | %s\n",
		color.New(color.FgHiBlack).Sprintf("%2d", moveNum),
		color.New(color.FgCyan, color.Bold).Sprintf("%-5s", turnName),
		color.New(color.Bold).Sprintf("%-7s", move),
		eval,
		loss,
		moveData.color.Sprint(moveData.text),
	)
}

func evalToWhite(share float64, turn chess.Color) float64 {
	var whiteShare float64

	if turn == chess.White {
		whiteShare = share
	} else {
		whiteShare = 100 - share
	}

	if whiteShare >= 99.9 {
		return 100
	}

	if whiteShare <= 0.1 {
		return -100
	}

	k := 0.00368208
	ratio := whiteShare / (100 - whiteShare)
	cp := math.Log(ratio) / k

	return cp / 100
}

func formatEval(eval float64, mate int) string {
	if mate > 0 {
		return fmt.Sprintf("+M%d", mate)
	}
	if mate < 0 {
		return fmt.Sprintf("-M%d", -mate)
	}
	return fmt.Sprintf("%+.2f", eval)
}
