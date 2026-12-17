package main

import (
	"os"

	"github.com/ShadeWe/chess-analyze/internal/analyzer"
	"github.com/ShadeWe/chess-analyze/internal/config"
	"github.com/ShadeWe/chess-analyze/internal/logger"
	"github.com/ShadeWe/chess-analyze/internal/stockfish"
	"github.com/corentings/chess/v2"
)

const (
	pgnPath = "tests/data/default.pgn"
)

func main() {

	log := logger.New()

	cfg, err := config.Load("config.yaml")

	if err != nil {
		log.Error().Msg("could not find config.yaml")
		return
	}

	pgnFile, err := os.Open(pgnPath)
	if err != nil {
		log.Error().Msg("failed open pgn")
	}
	defer pgnFile.Close()

	pgnGame, err := chess.PGN(pgnFile)
	if err != nil {
		log.Error().Msg("failed parsing pgn")
	}

	stockfish, err := stockfish.NewStockfish(log, cfg)
	if err != nil {
		log.Error().Msg("could not initialize stockfish")
	}

	analyzer := analyzer.NewAnalyzer(cfg, stockfish)

	analyzer.Analyze(chess.NewGame(pgnGame))
}
