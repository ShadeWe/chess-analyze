package analyzer

import (
	"fmt"
	"math"

	"github.com/ShadeWe/chess-analyze/internal/config"
	"github.com/ShadeWe/chess-analyze/internal/stockfish"
	"github.com/corentings/chess/v2"
	"github.com/fatih/color"
)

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

		evalAfter := evalToWhite(after.Share, positionAfter.Turn())

		loss := math.Max(before.Share+after.Share-100.0, 0)

		playedMoveSAN := (chess.AlgebraicNotation{}).Encode(positionBefore, move)

		printPosition(
			i+1,
			positionBefore.Turn().Name(),
			playedMoveSAN,
			formatEval(evalAfter, after.Mate),
			loss)
	}
}

func printPosition(moveNum int, turnName, move, eval string, loss float64) {
	fmt.Printf("%s  %s  %s  │ %8s │ Потеря: %5.1f%%\n",
		color.New(color.FgHiBlack).Sprintf("%2d", moveNum),
		color.New(color.FgCyan, color.Bold).Sprintf("%-5s", turnName),
		color.New(color.Bold).Sprintf("%-7s", move),
		eval,
		loss,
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
