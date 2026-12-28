package rsbe

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type BatchListEntry struct {
	ID            string `json:"id,omitempty"`
	Type          string `json:"batch_type,omitempty"`
	Number        uint   `json:"batch_number,omitempty"`
	Name          string `json:"name,omitempty"`
	Source        string `json:"source_file,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
	CollectionID  string `json:"coll_id,omitempty"`
	URL           string `json:"url,omitempty"`
	CollectionURL string `json:"coll_url,omitempty"`
	ReportURL     string `json:"report_url,omitempty"`
}

type BatchEntry struct {
	ID                string `json:"id,omitempty"`
	Type              string `json:"batch_type,omitempty"`
	Number            uint   `json:"batch_number,omitempty"`
	Name              string `json:"name,omitempty"`
	Source            string `json:"source_file,omitempty"`
	Notes             string `json:"notes,omitempty"`
	ExternalTicketRef string `json:"external_ticket_ref,omitempty"`
	CreatedAt         string `json:"created_at,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
	DeletedAt         string `json:"deleted_at,omitempty"`
	CollectionID      string `json:"coll_id,omitempty"`
	CollectionURL     string `json:"coll_url,omitempty"`
	BatchesURL        string `json:"batches_url,omitempty"`
	ReportURL         string `json:"report_url,omitempty"`
	LockVersion       int    `json:"lock_version"`
}

type BatchReport struct {
	TimeStamp string                   `json:"report_timestamp"`
	Info      BatchInfo                `json:"batch"`
	SEs       []BatchMemberSEListEntry `json:"ses"`
	IEs       []BatchMemberIEListEntry `json:"ies"`
}

type BatchInfo struct {
	ID        string     `json:"id"`
	Type      string     `json:"batch_type"`
	Number    uint       `json:"batch_number"`
	Name      string     `json:"name"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
	URL       string     `json:"url"`
	Stats     BatchStats `json:"stats"`
}

type BatchStats struct {
	Total   uint             `json:"total"`
	SEStats BatchMemberStats `json:"ses"`
	IEStats BatchMemberStats `json:"ies"`
}

type BatchMemberStats struct {
	Total  uint              `json:"total"`
	Groups []BatchGroupStats `json:"groups"`
}

type BatchGroupStats struct {
	PhaseStepStatus string `json:"phase_step_status"`
	Count           uint   `json:"count"`
	URL             string `json:"index_url"`
}

type BatchMemberSEListEntry struct {
	DigiID    string `json:"digi_id"`
	Phase     string `json:"phase"`
	Step      string `json:"step"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	SEURL     string `json:"url"`
}

type BatchMemberIEListEntry struct {
	SysNum    string `json:"sys_num"`
	Title     string `json:"title"`
	Phase     string `json:"phase"`
	Step      string `json:"step"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	IEURL     string `json:"url"`
}

func BatchList() (list []BatchListEntry, err error) {
	path := "/api/v0/batches"

	body, err := GetBody(path)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(body, &list)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func BatchGet(id string) (item BatchEntry, err error) {
	_, err = uuid.Parse(id)
	if err != nil {
		return BatchEntry{}, fmt.Errorf("id is not a UUID: %s", err.Error())
	}

	path := fmt.Sprintf("/api/v0/batches/%s", id)

	body, err := GetBody(path)
	if err != nil {
		return item, err
	}

	err = json.Unmarshal(body, &item)
	if err != nil {
		return item, err
	}

	return item, nil
}

func BatchReportGet(id string) (item BatchReport, err error) {
	path := fmt.Sprintf("/api/v0/batches/%s/report", id)

	body, err := GetBody(path)
	if err != nil {
		return item, err
	}

	err = json.Unmarshal(body, &item)
	if err != nil {
		return item, err
	}

	return item, nil
}

func BatchDelete(id string) (err error) {
	_, err = uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("id is not a UUID: %s", err.Error())
	}

	path := "/api/v0/batches/" + id

	err = Delete(path)
	if err != nil {
		return err
	}
	return nil
}

func BatchPurge(id string) (err error) {

	_, err = uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("id is not a UUID: %s", err.Error())
	}

	path := "/api/v0/batches/" + id

	err = Purge(path)
	if err != nil {
		return err
	}
	return nil
}

func (c *BatchEntry) Get() (err error) {
	_, err = uuid.Parse(c.ID)
	if err != nil {
		return fmt.Errorf("ID is not a UUID: %s", err.Error())
	}

	path := fmt.Sprintf("/api/v0/batches/%s", c.ID)

	body, err := GetBody(path)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, c)
	if err != nil {
		return err
	}

	return nil
}

func (c *BatchEntry) Create() (err error) {
	path := "/api/v0/batches"

	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	body, err := PostReturnBody(path, data)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, c)
	if err != nil {
		return err
	}

	return nil
}

func (c *BatchEntry) Update() (err error) {
	_, err = uuid.Parse(c.ID)
	if err != nil {
		return fmt.Errorf("ID is not a UUID: %s", err.Error())
	}

	path := "/api/v0/batches/" + c.ID

	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	err = Put(path, data)
	if err != nil {
		return err
	}

	return nil
}

func (c *BatchEntry) Delete() (err error) {
	return BatchDelete(c.ID)
}

func (c *BatchEntry) Purge() (err error) {
	return BatchPurge(c.ID)
}

func (e BatchListEntry) ToString() string {
	s := fmt.Sprintf("ID: %s, Type: %s, Number: %d, Name: %s, Source: %s, CollectionID: %s, CreatedAt: %s , UpdatedAt: %s, URL: %s, CollectionURL: %s",
		e.ID, e.Type, e.Number, e.Name, e.Source, e.CollectionID, e.CreatedAt, e.UpdatedAt, e.URL, e.CollectionURL)
	return s
}

func (e BatchEntry) ToString() string {
	s := fmt.Sprintf("ID: %s, Type: %s, Number: %d, Name: %s, Source: %s, CollectionID: %s, CreatedAt: %s , UpdatedAt: %s, CollectionURL: %s, BatchesURL: %s, LockVersion: %d, Notes: %s",
		e.ID, e.Type, e.Number, e.Name, e.Source, e.CollectionID, e.CreatedAt, e.UpdatedAt, e.CollectionURL, e.BatchesURL, e.LockVersion, e.Notes)
	return s
}
