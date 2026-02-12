package nanx

import "google.golang.org/protobuf/types/known/timestamppb"

func (n NullTime) Proto() *timestamppb.Timestamp {
	if !n.Valid {
		return nil
	}

	return timestamppb.New(n.Time)
}
