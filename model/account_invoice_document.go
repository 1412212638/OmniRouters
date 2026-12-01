package model

import "bytes"

// Require a PDF version line and final trailer marker before storing the
// document. The download controller serves it as a private attachment.
func validAccountInvoicePDF(document []byte) bool {
	if len(document) > MaxAccountInvoiceDocumentBytes || !bytes.HasPrefix(document, []byte("%PDF-")) {
		return false
	}
	headerEnd := bytes.IndexAny(document, "\r\n")
	return headerEnd == 8 &&
		(document[5] == '1' || document[5] == '2') && document[6] == '.' && document[7] >= '0' && document[7] <= '9' &&
		bytes.HasSuffix(bytes.TrimRight(document, "\x00\t\n\f\r "), []byte("%%EOF"))
}
