package tests

import (
	"os"
	"testing"

	"github.com/ShadeWe/chess-analyze/internal/analyzer"
	"github.com/ShadeWe/chess-analyze/internal/config"
	"github.com/ShadeWe/chess-analyze/internal/logger"
	"github.com/ShadeWe/chess-analyze/internal/stockfish"
	"github.com/corentings/chess/v2"
)

const (
	pgnPath = "data/game.pgn"
)

func TestAdd(t *testing.T) {

	log := logger.New()

	cfg := config.Config{
		Stockfish: config.StockfishConfig{
			Path:  `C:\Users\shadewe\Desktop\stockfish\stockfish.exe`,
			Depth: 18,
		},
	}

	pgnFile, err := os.Open(pgnPath)
	if err != nil {
		t.Fatal("failed open pgn")
	}
	defer pgnFile.Close()

	pgnGame, err := chess.PGN(pgnFile)
	if err != nil {
		t.Fatal("failed parsing pgn")
	}

	stockfish, err := stockfish.NewStockfish(log, cfg)
	if err != nil {
		t.Fatal("could not initialize stockfish")
	}

	analyzer := analyzer.NewAnalyzer(cfg, stockfish)

	analyzer.Analyze(chess.NewGame(pgnGame))

}
