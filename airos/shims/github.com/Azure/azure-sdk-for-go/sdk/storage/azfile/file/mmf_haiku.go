//go:build haiku

// Copyright (c) Microsoft Corporation. All rights reserved.
// Licensed under the MIT License. See License.txt in the project root for license information.

package file

// mmb is a transfer buffer. On Haiku it is a plain heap allocation rather
// than an anonymous memory mapping.
type mmb []byte

// newMMB creates a new buffer with the specified size
func newMMB(size int64) (mmb, error) {
	return make(mmb, size), nil
}

// delete releases the buffer
func (m *mmb) delete() {
	*m = nil
}
