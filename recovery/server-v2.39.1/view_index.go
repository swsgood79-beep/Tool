package main

// These indexes live only for a single locked snapshot. Keep first-match
// semantics for projects and shipping records, and source order for contacts.
type shipmentKey struct{ project, event int64 }
type lotKey struct {
	shipmentKey
	group, lot string
}
type viewIndex struct {
	orders    map[int64]*Project
	shipments map[shipmentKey]bool
	lots      map[lotKey]*ShippingRecord
	clients   map[string][]ClientNote
	designers map[string][]Designer
}

func indexView(s *State) *viewIndex {
	x := &viewIndex{make(map[int64]*Project, len(s.Projects)), make(map[shipmentKey]bool, len(s.ShippingRecords)), map[lotKey]*ShippingRecord{}, map[string][]ClientNote{}, map[string][]Designer{}}
	for i := range s.Projects {
		p := &s.Projects[i]
		if x.orders[p.ID] == nil {
			x.orders[p.ID] = p
		}
	}
	for i := range s.ShippingRecords {
		r := &s.ShippingRecords[i]
		k := shipmentKey{r.Project.ID, r.Project.Shipping.EventID}
		x.shipments[k] = true
		l := lotKey{k, r.DeliveryGroup, r.DeliveryID}
		if x.lots[l] == nil {
			x.lots[l] = r
		}
	}
	for _, c := range s.ClientNotes {
		x.clients[c.ID] = append(x.clients[c.ID], c)
	}
	for _, d := range s.Designers {
		x.designers[d.ID] = append(x.designers[d.ID], d)
	}
	return x
}
