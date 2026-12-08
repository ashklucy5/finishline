package security

// FormatVersion reports the encrypted attachment container version.
func (s *AttachmentStore) FormatVersion() int {
	return int(attachmentFormatVersion)
}
