package layout

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeleteField(t *testing.T) {
	// A layout with the field in a section, the multiline fields, the mini
	// layout, a related list and the summary layout.
	path := filepath.Join(t.TempDir(), "Account-Test Layout.layout")
	if err := os.WriteFile(path, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Layout xmlns="http://soap.sforce.com/2006/04/metadata">
    <layoutSections>
        <customLabel>true</customLabel>
        <detailHeading>false</detailHeading>
        <editHeading>true</editHeading>
        <label>Information</label>
        <layoutColumns>
            <layoutItems>
                <behavior>Required</behavior>
                <field>Account.Name</field>
            </layoutItems>
            <layoutItems>
                <behavior>Edit</behavior>
                <field>TestField__c</field>
            </layoutItems>
        </layoutColumns>
        <layoutColumns>
            <layoutItems>
                <behavior>Edit</behavior>
                <field>Account.Type</field>
            </layoutItems>
        </layoutColumns>
        <style>TwoColumnsTopToBottom</style>
    </layoutSections>
    <miniLayout>
        <fields>Account.Name</fields>
        <fields>TestField__c</fields>
    </miniLayout>
    <multilineLayoutFields>TestField__c</multilineLayoutFields>
    <multilineLayoutFields>Description</multilineLayoutFields>
    <relatedLists>
        <fields>FULL_NAME</fields>
        <fields>TestField__c</fields>
        <fields>CONTACT.EMAIL</fields>
        <relatedList>Contacts</relatedList>
    </relatedLists>
    <summaryLayout>
        <masterLabel></masterLabel>
        <sizeX></sizeX>
        <sizeY></sizeY>
        <summaryLayoutItems>
            <field>Account.Name</field>
            <posX>0</posX>
            <posY>0</posY>
        </summaryLayoutItems>
        <summaryLayoutItems>
            <field>TestField__c</field>
            <posX>1</posX>
            <posY>0</posY>
        </summaryLayoutItems>
        <summaryLayoutStyle></summaryLayoutStyle>
    </summaryLayout>
</Layout>
`), 0644); err != nil {
		t.Fatal(err)
	}
	testLayout, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	t.Run("delete_existing_field_from_all_locations", func(t *testing.T) {
		// Delete TestField__c which appears in multiple places
		err := testLayout.DeleteField("TestField__c")
		assert.NoError(t, err)

		// Verify the field was deleted from layoutSections
		fieldFoundInLayout := false
		for _, section := range testLayout.LayoutSections {
			for _, column := range section.LayoutColumns {
				for _, item := range column.LayoutItems {
					if item.Field != nil && item.Field.Text == "TestField__c" {
						fieldFoundInLayout = true
					}
				}
			}
		}
		assert.False(t, fieldFoundInLayout, "TestField__c should have been deleted from layout sections")

		// Verify the field was deleted from multilineLayoutFields
		fieldFoundInMultiline := false
		for _, field := range testLayout.MultilineLayoutFields {
			if field.Text == "TestField__c" {
				fieldFoundInMultiline = true
			}
		}
		assert.False(t, fieldFoundInMultiline, "TestField__c should have been deleted from multiline fields")

		// Verify the field was deleted from miniLayout
		fieldFoundInMini := false
		if testLayout.MiniLayout != nil {
			for _, field := range testLayout.MiniLayout.Fields {
				if field.Text == "TestField__c" {
					fieldFoundInMini = true
				}
			}
		}
		assert.False(t, fieldFoundInMini, "TestField__c should have been deleted from mini layout")

		// Verify the field was deleted from relatedLists
		fieldFoundInRelated := false
		for _, relatedList := range testLayout.RelatedLists {
			for _, field := range relatedList.Fields {
				if field.Text == "TestField__c" {
					fieldFoundInRelated = true
				}
			}
		}
		assert.False(t, fieldFoundInRelated, "TestField__c should have been deleted from related lists")

		// Verify the field was deleted from summaryLayout
		fieldFoundInSummary := false
		if testLayout.SummaryLayout != nil {
			for _, item := range testLayout.SummaryLayout.SummaryLayoutItems {
				if item.Field != nil && item.Field.Text == "TestField__c" {
					fieldFoundInSummary = true
				}
			}
		}
		assert.False(t, fieldFoundInSummary, "TestField__c should have been deleted from summary layout")

		// Verify other fields are still present
		assert.Equal(t, "Account.Name", testLayout.LayoutSections[0].LayoutColumns[0].LayoutItems[0].Field.Text)
		assert.Equal(t, "Account.Type", testLayout.LayoutSections[0].LayoutColumns[1].LayoutItems[0].Field.Text)
		assert.Equal(t, 1, len(testLayout.MultilineLayoutFields))
		assert.Equal(t, "Description", testLayout.MultilineLayoutFields[0].Text)
	})

	t.Run("delete_nonexistent_field", func(t *testing.T) {
		// Try to delete a field that doesn't exist
		err := testLayout.DeleteField("NonExistentField__c")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "field 'NonExistentField__c' not found")
	})
}
