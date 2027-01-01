package report

import (
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
	"github.com/ForceCLI/force-md/registry"
)

const NAME = "Report"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// Report holds a report's file.
type Report struct {
	metadata.MetadataInfo
	XMLName xml.Name `xml:"Report"`
	Xmlns   string   `xml:"xmlns,attr"`
	Xsi     string   `xml:"xmlns:xsi,attr,omitempty"`
	ReportElements
}

func (c *Report) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

// KeepEmptyElements marks reports as written with empty elements open, as
// Salesforce writes <value></value> in filter criteria.
func (c *Report) KeepEmptyElements() {}

func (c *Report) Type() metadata.MetadataType {
	return NAME
}

func (c *Report) Files(format metadata.Format) (map[string][]byte, error) {
	// Get the original path from metadata info
	originalPath := string(c.MetadataInfo.Path())

	// Extract the folder structure from the original path
	// e.g., reports/CRM_Admin_Exception_Reports/SystemAdminExceptionDashboard/Accounts_For_Merging_DSj.report-meta.xml
	// Should preserve: CRM_Admin_Exception_Reports/SystemAdminExceptionDashboard/Accounts_For_Merging_DSj

	// Get the directory name for reports
	dirName := registry.GetCanonicalDirectoryName(NAME)

	// Get relative path within the reports directory
	var relativePath string
	if within, ok := metadata.PathWithinDirectory(originalPath, "reports"); ok {
		relativePath = within
	}

	if relativePath == "" {
		return nil, fmt.Errorf("could not extract report path from %s", originalPath)
	}

	// Remove the file extension and -meta.xml suffix to get the clean relative path
	relativePath = strings.TrimSuffix(relativePath, "-meta.xml")
	relativePath = strings.TrimSuffix(relativePath, ".report")

	// Marshal the metadata to XML using internal.Marshal to get proper formatting
	xmlContent, err := internal.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal report metadata: %w", err)
	}

	files := make(map[string][]byte)

	var fileName string
	switch format {
	case metadata.SourceFormat:
		// Source format: preserve folder structure and add -meta.xml suffix
		fileName = relativePath + ".report-meta.xml"
	case metadata.MetadataFormat:
		// Metadata format: preserve folder structure, no -meta.xml suffix
		fileName = relativePath + ".report"
	default:
		return nil, fmt.Errorf("unsupported format: %v", format)
	}

	files[filepath.Join(dirName, fileName)] = xmlContent

	return files, nil
}

func Open(path string) (*Report, error) {
	p := &Report{}
	return p, metadata.ParseMetadataXml(p, path)
}

func (r *Report) DeleteField(fieldName string) error {
	fieldDeleted := false

	// Filter out the field from columns
	filteredColumns := r.Columns[:0]
	for _, column := range r.Columns {
		// Match exact field name or field name with object prefix (e.g., Object__c$Field__c)
		fieldText := column.Field.String()
		if fieldText == fieldName || strings.HasSuffix(fieldText, "$"+fieldName) {
			fieldDeleted = true
			// Skip this column
			continue
		}
		filteredColumns = append(filteredColumns, column)
	}
	r.Columns = filteredColumns

	// Also check and remove the field from groupingsAcross
	filteredGroupingsAcross := r.GroupingsAcross[:0]
	for _, grouping := range r.GroupingsAcross {
		fieldText := grouping.Field.String()
		if fieldText == fieldName || strings.HasSuffix(fieldText, "$"+fieldName) {
			fieldDeleted = true
			// Skip this grouping
			continue
		}
		filteredGroupingsAcross = append(filteredGroupingsAcross, grouping)
	}
	r.GroupingsAcross = filteredGroupingsAcross

	// Also check and remove the field from groupingsDown
	filteredGroupingsDown := r.GroupingsDown[:0]
	for _, grouping := range r.GroupingsDown {
		fieldText := grouping.Field.String()
		if fieldText == fieldName || strings.HasSuffix(fieldText, "$"+fieldName) {
			fieldDeleted = true
			// Skip this grouping
			continue
		}
		filteredGroupingsDown = append(filteredGroupingsDown, grouping)
	}
	r.GroupingsDown = filteredGroupingsDown

	// Also check and remove the field from filter criteriaItems
	if r.Filter != nil {
		filteredCriteriaItems := r.Filter.CriteriaItems[:0]
		for _, criteria := range r.Filter.CriteriaItems {
			fieldText := criteria.Column.String()
			if fieldText == fieldName || strings.HasSuffix(fieldText, "$"+fieldName) {
				fieldDeleted = true
				// Skip this criteria
				continue
			}
			filteredCriteriaItems = append(filteredCriteriaItems, criteria)
		}
		r.Filter.CriteriaItems = filteredCriteriaItems
	}

	// Also check and remove the field from buckets sourceColumnName
	filteredBuckets := r.Buckets[:0]
	for _, bucket := range r.Buckets {
		fieldText := bucket.SourceColumnName.String()
		if fieldText == fieldName || strings.HasSuffix(fieldText, "$"+fieldName) {
			fieldDeleted = true
			// Skip this bucket
			continue
		}
		filteredBuckets = append(filteredBuckets, bucket)
	}
	r.Buckets = filteredBuckets

	if !fieldDeleted {
		return fmt.Errorf("field '%s' not found in report", fieldName)
	}

	return nil
}
