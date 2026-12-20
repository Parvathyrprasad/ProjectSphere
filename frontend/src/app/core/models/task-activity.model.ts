
export interface TaskComment {
  id: string;
  task_id: string;
  author_id: string;
  body: string;
  created_at: string;
}

export interface TaskCommentListResponse {
  comments: TaskComment[];
}

export interface CreateTaskCommentRequest {
  body: string;
}

export interface CreateTaskCommentResponse {
  message: string;
  comment: TaskComment;
}

export interface TaskAttachment {
  id: string;
  task_id: string;
  uploaded_by_id: string;
  file_name: string;
  mime_type: string;
  size_bytes: number;
  created_at: string;
}

export interface TaskAttachmentListResponse {
  attachments: TaskAttachment[];
}

export interface CreateTaskAttachmentResponse {
  message: string;
  attachment: TaskAttachment;
}

export interface DeleteTaskAttachmentResponse {
  message: string;
}
