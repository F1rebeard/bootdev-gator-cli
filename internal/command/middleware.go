package command

import (
	"bootDev_Gator/internal/database"
	"bootDev_Gator/internal/state"
	"context"
)

func MiddlewareLoggedIn(
	handler func(s *state.State, cmd Command, user database.User) error,
) func(s *state.State, command Command) error {
	return func(s *state.State, command Command) error {
		currentUserName := s.Config.CurrentUserName
		currentUser, err := s.Database.GetUser(context.Background(), currentUserName)
		if err != nil {
			return err
		}
		return handler(s, command, currentUser)
	}
}
