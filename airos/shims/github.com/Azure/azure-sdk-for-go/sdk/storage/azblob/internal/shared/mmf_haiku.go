//go:build haiku

// Copyright (c) Microsoft Corporation. All rights reserved.
// Licensed under the MIT License. See License.txt in the project root for license information.

package shared

// Mmb is a transfer buffer. On Haiku it is a plain heap allocation rather
// than an anonymous memory mapping.
type Mmb []byte

// NewMMB creates a new buffer with the specified size
func NewMMB(size int64) (Mmb, error) {
	return make(Mmb, size), nil
}

// Delete releases the buffer
func (m *Mmb) Delete() {
	*m = nil
}
