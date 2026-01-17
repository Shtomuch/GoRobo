package documentstore

import "sort"

type indexEntry struct {
	value      string
	documentID string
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

	entry := indexEntry{value: value, documentID: documentID}

	pos := sort.Search(len(idx.entries), func(i int) bool {
		if idx.entries[i].value == entry.value {
			return idx.entries[i].documentID >= entry.documentID
		}
		return idx.entries[i].value >= entry.value
	})

	idx.entries = append(idx.entries, indexEntry{})
	copy(idx.entries[pos+1:], idx.entries[pos:])
	idx.entries[pos] = entry
}

func (idx *index) remove(documentID string) {
	newEntries := make([]indexEntry, 0, len(idx.entries))
	for _, e := range idx.entries {
		if e.documentID != documentID {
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
			return idx.entries[i].value >= *minValue
		})
	}

	if maxValue != nil {
		endPos = sort.Search(len(idx.entries), func(i int) bool {
			return idx.entries[i].value > *maxValue
		})
	}

	if startPos >= endPos {
		return []string{}
	}

	result := make([]string, 0, endPos-startPos)
	if desc {
		for i := endPos - 1; i >= startPos; i-- {
			result = append(result, idx.entries[i].documentID)
		}
	} else {
		for i := startPos; i < endPos; i++ {
			result = append(result, idx.entries[i].documentID)
		}
	}

	return result
}

type indexDump struct {
	FieldName string       `json:"field_name"`
	Entries   []indexEntry `json:"entries"`
}

func (idx *index) dump() indexDump {
	entries := make([]indexEntry, len(idx.entries))
	copy(entries, idx.entries)
	return indexDump{
		FieldName: idx.fieldName,
		Entries:   entries,
	}
}

func (idx *index) restore(dump indexDump) {
	idx.fieldName = dump.FieldName
	idx.entries = make([]indexEntry, len(dump.Entries))
	copy(idx.entries, dump.Entries)
}
