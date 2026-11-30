package CommandHelpers

import (
	InternalRss "GatorRss/internal"
	"GatorRss/internal/database"
	"context"
)

func DefaultLogin(handler func(s *InternalRss.State, cmd InternalRss.Command, user database.User) error) func(*InternalRss.State, InternalRss.Command) error {

	adaptedFunc := func(s *InternalRss.State, cmd InternalRss.Command) error {
		uid, err := s.Db.GetUser(context.Background(), s.Config.Current_user_name)
		if err != nil {
			return err
		}
		return handler(s, cmd, uid)
	}

	return adaptedFunc
}
