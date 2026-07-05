package fsm

import (
	"github.com/canopy-network/canopy/lib"
	"google.golang.org/protobuf/proto"
)

// unmarshalProto is a generic helper that deserializes bytes into a new proto.Message of type T.
// It replaces the repetitive unmarshalAccount, unmarshalPool, unmarshalSupply, unmarshalValidator patterns.
func unmarshalProto[T any, PT interface {
	*T
	proto.Message
}](bz []byte) (*T, lib.ErrorI) {
	obj := new(T)
	if err := lib.Unmarshal(bz, PT(obj)); err != nil {
		return nil, err
	}
	return obj, nil
}

// modifySupply is a generic helper for the get→modify→set pattern used by all supply modification functions.
// The callback receives the Supply and performs the mutation; modifySupply handles Get/Set.
func (s *StateMachine) modifySupply(modify func(supply *Supply) lib.ErrorI) lib.ErrorI {
	supply, err := s.GetSupply()
	if err != nil {
		return err
	}
	if err = modify(supply); err != nil {
		return err
	}
	return s.SetSupply(supply)
}
