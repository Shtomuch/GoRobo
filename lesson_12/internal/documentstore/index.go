package documentstore

import "sort"

type indexEntry struct {
	Value      string `json:"value"`
	DocumentID string `json:"document_id"`
}

type index struct {
	fieldName string
	entries   []indexEntry
}

func newIndex(fieldName string) *index {
	return &index{
		fieldName: fieldName,
		entries:   make([]indexEntry, 0),
	}
}

func (idx *index) insert(value, documentID string) {
	idx.remove(documentID)

	entry := indexEntry{Value: value, DocumentID: documentID}

	pos := sort.Search(len(idx.entries), func(i int) bool {
		if idx.entries[i].Value == entry.Value {
			return idx.entries[i].DocumentID >= entry.DocumentID
		}
		return idx.entries[i].Value >= entry.Value
	})

	idx.entries = append(idx.entries, indexEntry{})
	copy(idx.entries[pos+1:], idx.entries[pos:])
	idx.entries[pos] = entry
}

func (idx *index) remove(documentID string) {
	newEntries := make([]indexEntry, 0, len(idx.entries))
	for _, e := range idx.entries {
		if e.DocumentID != documentID {
			newEntries = append(newEntries, e)
		}
	}
	idx.entries = newEntries
}

func (idx *index) query(minValue, maxValue *string, desc bool) []string {
	if len(idx.entries) == 0 {
		return []string{}
	}

	startPos := 0
	endPos := len(idx.entries)

	if minValue != nil {
		startPos = sort.Search(len(idx.entries), func(i int) bool {
			return idx.entries[i].Value >= *minValue
		})
	}

	if maxValue != nil {
		endPos = sort.Search(len(idx.entries), func(i int) bool {
			return idx.entries[i].Value > *maxValue
		})
	}

	if startPos >= endPos {
		return []string{}
	}

	result := make([]string, 0, endPos-startPos)
	if desc {
		for i := endPos - 1; i >= startPos; i-- {
			result = append(result, idx.entries[i].DocumentID)
		}
	} else {
		for i := startPos; i < endPos; i++ {
			result = append(result, idx.entries[i].DocumentID)
		}
	}

	return result
}

type IndexDump struct {
	FieldName string       `json:"field_name"`
	Entries   []indexEntry `json:"entries"`
}

func (idx *index) dump() IndexDump {
	entries := make([]indexEntry, len(idx.entries))
	copy(entries, idx.entries)
	return IndexDump{
		FieldName: idx.fieldName,
		Entries:   entries,
	}
}

func (idx *index) restore(dump IndexDump) {
	idx.fieldName = dump.FieldName
	idx.entries = make([]indexEntry, len(dump.Entries))
	copy(idx.entries, dump.Entries)
}
