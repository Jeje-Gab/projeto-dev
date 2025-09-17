package entity

import "time"

type Declaration struct {
	ID              int64     `json:"id"`
	StudentName     string    `json:"student_name"`
	DeclarationType string    `json:"declaration_type"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	AttachmentUUID  *string   `json:"attachment_uuid,omitempty"`
	S3ObjectKey     *string   `json:"s3_object_key,omitempty"`
	FileURL         *string   `json:"file_url,omitempty"`
}
