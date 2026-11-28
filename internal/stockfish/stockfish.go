package stockfish

import (
	"fmt"
	"math"

	"github.com/ShadeWe/chess-analyze/internal/config"
	"github.com/corentings/chess/v2"
	"github.com/corentings/chess/v2/uci"
	"github.com/rs/zerolog"
)

type Evaluation struct {
	Share    float64 `json:"share"`
	BestMove string  `json:"best_move"`
	Mate     int     `json:"mate"`
}

type Stockfish struct {
	log    zerolog.Logger
	engine *uci.Engine
}

func NewStockfish(log zerolog.Logger, cfg config.Config) (*Stockfish, error) {

	eng, err := uci.New(cfg.Stockfish.Path)
	if err != nil {
		log.Error().Err(err).Msg("could not start stockfish")
		return nil, err
	}

	return &Stockfish{log: log, engine: eng}, nil
}

func (s *Stockfish) Run() error {

	var err = s.engine.Run(
		uci.CmdUCI,
		uci.CmdIsReady,
		uci.CmdUCINewGame,
	)

	if err != nil {
		s.log.Error().Err(err).Msg("error while initialization")
		return err
	}

	return nil
}

func (a *Stockfish) EvaluatePosition(
	position *chess.Position,
	depth int,
) (Evaluation, error) {

	if len(position.ValidMoves()) == 0 {
		return Evaluation{}, fmt.Errorf("no valid moves")
	}

	err := a.engine.Run(
		uci.CmdPosition{Position: position},
		uci.CmdGo{Depth: depth},
	)

	if err != nil {
		return Evaluation{}, err
	}

	search := a.engine.SearchResults()
	bestMove := search.BestMove.String()

	score := search.Info.Score

	if score.Mate != 0 {
		share := 0.0
		if score.Mate > 0 {
			share = 100.0
		}
		return Evaluation{Share: share, BestMove: bestMove, Mate: score.Mate}, nil
	}

	cp := float64(score.CP)

	share := 100.0 / (1.0 + math.Exp(-0.00368208*cp))

	return Evaluation{
		Share:    share,
		BestMove: bestMove,
		Mate:     0,
	}, nil
}
