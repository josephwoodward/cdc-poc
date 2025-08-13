package main

import (
	"fmt"
	"sort"
)

type CDCMessage struct {
	LSN         string   `json:"lsn"`
	Table       string   `json:"table"`
	Operation   string   `json:"op"`
	UpdateMask  []bool   `json:"update_mask,omitempty"`
	ChangedCols []string `json:"changed_cols,omitempty"`
}

// Validator keeps track of seen LSNs and checks ordering
type Validator struct {
	lastLSNPerTable map[string]string
	seenLSNs        map[string]struct{}
}

func NewValidator() *Validator {
	return &Validator{
		lastLSNPerTable: make(map[string]string),
		seenLSNs:        make(map[string]struct{}),
	}
}

func (v *Validator) Check(msg CDCMessage) {
	// 1. Check for duplicate LSNs
	if _, exists := v.seenLSNs[msg.LSN]; exists {
		fmt.Printf("[ERROR] Duplicate LSN detected: %s (%s)\n", msg.LSN, msg.Table)
	}
	v.seenLSNs[msg.LSN] = struct{}{}

	// 2. Check ordering per table
	if last, ok := v.lastLSNPerTable[msg.Table]; ok && last > msg.LSN {
		fmt.Printf("[ERROR] Out-of-order LSN for table %s: last=%s current=%s\n", msg.Table, last, msg.LSN)
	}
	v.lastLSNPerTable[msg.Table] = msg.LSN

	// 3. Optional: Check update mask vs changed columns
	if len(msg.UpdateMask) > 0 && len(msg.ChangedCols) > 0 {
		maskCols := []string{}
		for i, changed := range msg.UpdateMask {
			if changed {
				maskCols = append(maskCols, fmt.Sprintf("col%d", i+1))
			}
		}
		sort.Strings(maskCols)
		sort.Strings(msg.ChangedCols)

		if fmt.Sprintf("%v", maskCols) != fmt.Sprintf("%v", msg.ChangedCols) {
			fmt.Printf("[ERROR] Update mask mismatch at LSN %s: mask=%v changed=%v\n",
				msg.LSN, maskCols, msg.ChangedCols)
		}
	}
}

// func main() {
// 	validator := NewValidator()

// 	decoder := json.NewDecoder(os.Stdin)
// 	for {
// 		var msg CDCMessage
// 		if err := decoder.Decode(&msg); err != nil {
// 			if err == io.EOF {
// 				break
// 			}
// 			fmt.Fprintf(os.Stderr, "decode error: %v\n", err)
// 			continue
// 		}
// 		validator.Check(msg)
// 	}

// 	fmt.Println("Validation complete.")
// }
