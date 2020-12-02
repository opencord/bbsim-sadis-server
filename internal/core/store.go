/*
 * Copyright 2018-present Open Networking Foundation

 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 * http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package core

import (
	"context"
	"errors"
	"fmt"
	"github.com/opencord/voltha-lib-go/v4/pkg/log"
)

type Store struct {
	olts map[string]SadisOltEntry
	onus map[string]SadisOnuEntryV2
	bps  map[string]SadisBWPEntry
}

func NewStore() *Store {
	return &Store{
		olts: make(map[string]SadisOltEntry),
		onus: make(map[string]SadisOnuEntryV2),
		bps:  make(map[string]SadisBWPEntry),
	}
}

func (s *Store) addOlt(ctx context.Context, entry SadisOltEntry) {
	logger.Debugw(ctx, "adding-olt", log.Fields{"olt": entry})
	s.olts[entry.ID] = entry
}

func (s *Store) addOnu(ctx context.Context, entry SadisOnuEntryV2) {
	logger.Debugw(ctx, "adding-onu", log.Fields{"onu": entry})
	s.onus[entry.ID] = entry
}

func (s *Store) addBp(ctx context.Context, entry SadisBWPEntry) {
	logger.Debugw(ctx, "adding-bp", log.Fields{"bp": entry})
	s.bps[entry.ID] = entry
}

func (s *Store) getOlt(ctx context.Context, id string) (*SadisOltEntry, error) {
	logger.Debugw(ctx, "getting-olt", log.Fields{"olt": id})
	if entry, ok := s.olts[id]; ok {
		return &entry, nil
	}
	return nil, errors.New(fmt.Sprintf("olt-not-found-in-store"))
}

func (s *Store) getOnu(ctx context.Context, id string) (*SadisOnuEntryV2, error) {
	logger.Debugw(ctx, "getting-onu", log.Fields{"onu": id})
	if entry, ok := s.onus[id]; ok {
		return &entry, nil
	}
	return nil, errors.New(fmt.Sprintf("onu-not-found-in-store"))
}

func (s *Store) getBp(ctx context.Context, id string) (*SadisBWPEntry, error) {
	logger.Debugw(ctx, "getting-bp", log.Fields{"bp": id})
	if entry, ok := s.bps[id]; ok {
		return &entry, nil
	}
	return nil, errors.New(fmt.Sprintf("bp-not-found-in-store"))
}
