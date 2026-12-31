package ontology

import (
	"encoding/json"
	"fmt"
)

// FieldPairs are the field_values of an entity in a proposal. The array [2]string
// would drop a third element and read a missing one or a null as "".
type FieldPairs [][2]string

func (p *FieldPairs) UnmarshalJSON(data []byte) error {
	var pairs [][]*string
	if err := json.Unmarshal(data, &pairs); err != nil {
		return err
	}
	if pairs == nil {
		*p = nil
		return nil
	}
	*p = make(FieldPairs, len(pairs))
	for i, pair := range pairs {
		if len(pair) != 2 || pair[0] == nil || pair[1] == nil {
			return fmt.Errorf("field_values[%d] must be a pair of a name and a value, both strings", i)
		}
		(*p)[i] = [2]string{*pair[0], *pair[1]}
	}
	return nil
}
