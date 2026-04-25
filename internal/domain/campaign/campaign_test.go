package campaing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	name = "Test Campaing"
	content = "This is a test campaing."
	emails = []string{"test1@example.com", "test2@example.com"}
)
func TestNewCampaing_CreateCampaing(t *testing.T) {

	assert := assert.New(t)

	
	campaing, _ := NewCampaing(name, content, emails)

	assert.Equal(name, campaing.Name, "Campaing name should match")
	assert.Equal(content, campaing.Content, "Campaing content should match")
	assert.Equal(len(emails), len(campaing.Contacts), "Number of contacts should match")



}

func TestNewCampaing_IDIsNotNil(t *testing.T) {
	assert := assert.New(t)


	
	campaing, _ := NewCampaing(name, content, emails)
	assert.NotEmpty(campaing.ID, "Generated ID should not be empty")
}



func TestNewCampaing_CreatedOnMustBeNow(t *testing.T) {
	assert := assert.New(t)

	now := time.Now().Add(-time.Minute) // Allow for a small time difference
	
	campaing, _ := NewCampaing(name, content, emails)
	assert.Greater(campaing.CreatedOn, now)
}

func TestNewCampaing_MustValidateName(t *testing.T) {
	assert := assert.New(t)
	_, err := NewCampaing("", content, emails)
	assert.Equal("Campaing name cannot be empty", err.Error())

}

func TestNewCampaing_MustValidateContent(t *testing.T) {
	assert := assert.New(t)	
	_, err := NewCampaing(name, "", emails)
	assert.Equal("Campaing content cannot be empty", err.Error())

}

func TestNewCampaing_MustValidateContacts(t *testing.T) {
	assert := assert.New(t)	
	_, err := NewCampaing(name, content, []string{})
	assert.Equal("Campaing must have at least one contact", err.Error())

}