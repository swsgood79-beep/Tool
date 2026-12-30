package main

type shipmentCounts struct{ Files, Videos int }

func (c *shipmentCounts) add(kind string) {
	switch kind {
	case "video":
		c.Videos++
	case "file":
		c.Files++
	}
}

// Count original attachments only. Playback copies and upload chunks are internal.
func (r ShippingRecord) AttachmentCounts() shipmentCounts {
	if r.overviewAttachments != nil {
		return *r.overviewAttachments
	}
	var c shipmentCounts
	for _, file := range r.Attachments {
		c.add(file.Kind)
	}
	return c
}
