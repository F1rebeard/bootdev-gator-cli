package state

import (
	"bootDev_Gator/internal/config"
	"bootDev_Gator/internal/database"
)

type State struct {
	Config   *config.Config
	Database *database.Queries
}
