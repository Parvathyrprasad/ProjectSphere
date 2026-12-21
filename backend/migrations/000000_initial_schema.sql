-- ProjectSphere initial schema baseline.
-- Derived from the December 18, 2026 schema-only backup.
-- This represents the schema before migrations 000001 through 000004.
-- No application data is included.

--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: attachments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attachments (
    id uuid NOT NULL,
    file_name character varying NOT NULL,
    storage_path character varying NOT NULL,
    content_type character varying DEFAULT 'application/octet-stream'::character varying NOT NULL,
    size_bytes bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone NOT NULL,
    task_id uuid NOT NULL,
    tenant_id uuid NOT NULL,
    uploaded_by uuid NOT NULL
);


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id uuid NOT NULL,
    action character varying NOT NULL,
    entity_type character varying NOT NULL,
    entity_id uuid,
    metadata jsonb,
    created_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    actor_id uuid
);


--
-- Name: comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.comments (
    id uuid NOT NULL,
    body text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    task_id uuid NOT NULL,
    tenant_id uuid NOT NULL,
    author_id uuid NOT NULL
);


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id uuid NOT NULL,
    type character varying NOT NULL,
    title character varying NOT NULL,
    message character varying DEFAULT ''::character varying NOT NULL,
    is_read boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL
);


--
-- Name: project_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_members (
    id uuid NOT NULL,
    tenant_id uuid NOT NULL,
    role_in_project character varying DEFAULT 'MEMBER'::character varying NOT NULL,
    created_at timestamp with time zone NOT NULL,
    project_id uuid NOT NULL,
    user_id uuid NOT NULL
);


--
-- Name: projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.projects (
    id uuid NOT NULL,
    name character varying NOT NULL,
    description text DEFAULT ''::text,
    status character varying DEFAULT 'PLANNING'::character varying NOT NULL,
    priority character varying DEFAULT 'MEDIUM'::character varying NOT NULL,
    start_date timestamp with time zone,
    due_date timestamp with time zone,
    manager_id uuid,
    created_by uuid,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL
);


--
-- Name: support_access_grants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.support_access_grants (
    id uuid NOT NULL,
    granted_by uuid NOT NULL,
    granted_to uuid NOT NULL,
    reason text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL
);


--
-- Name: tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tasks (
    id uuid NOT NULL,
    title character varying NOT NULL,
    description text DEFAULT ''::text,
    status character varying DEFAULT 'TODO'::character varying NOT NULL,
    priority character varying DEFAULT 'MEDIUM'::character varying NOT NULL,
    assignee_id uuid,
    created_by uuid,
    due_date timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    project_id uuid NOT NULL,
    tenant_id uuid NOT NULL
);


--
-- Name: tenants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tenants (
    id uuid NOT NULL,
    name character varying NOT NULL,
    slug character varying NOT NULL,
    contact_email character varying,
    contact_phone character varying,
    status character varying DEFAULT 'ACTIVE'::character varying NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    email character varying NOT NULL,
    password_hash character varying NOT NULL,
    full_name character varying NOT NULL,
    role character varying NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid
);


--
-- Name: attachments attachments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (id);


--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);


--
-- Name: comments comments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: project_members project_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (id);


--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);


--
-- Name: support_access_grants support_access_grants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_access_grants
    ADD CONSTRAINT support_access_grants_pkey PRIMARY KEY (id);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (id);


--
-- Name: tenants tenants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT tenants_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: attachment_tenant_id_task_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attachment_tenant_id_task_id ON public.attachments USING btree (tenant_id, task_id);


--
-- Name: auditlog_tenant_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auditlog_tenant_id_created_at ON public.audit_logs USING btree (tenant_id, created_at);


--
-- Name: auditlog_tenant_id_entity_type_entity_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auditlog_tenant_id_entity_type_entity_id ON public.audit_logs USING btree (tenant_id, entity_type, entity_id);


--
-- Name: comment_tenant_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX comment_tenant_id_created_at ON public.comments USING btree (tenant_id, created_at);


--
-- Name: comment_tenant_id_task_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX comment_tenant_id_task_id ON public.comments USING btree (tenant_id, task_id);


--
-- Name: notification_tenant_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notification_tenant_id_created_at ON public.notifications USING btree (tenant_id, created_at);


--
-- Name: notification_tenant_id_user_id_is_read; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notification_tenant_id_user_id_is_read ON public.notifications USING btree (tenant_id, user_id, is_read);


--
-- Name: project_tenant_id_due_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_tenant_id_due_date ON public.projects USING btree (tenant_id, due_date);


--
-- Name: project_tenant_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_tenant_id_status ON public.projects USING btree (tenant_id, status);


--
-- Name: projectmember_tenant_id_project_id_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX projectmember_tenant_id_project_id_user_id ON public.project_members USING btree (tenant_id, project_id, user_id);


--
-- Name: supportaccessgrant_tenant_id_granted_to_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX supportaccessgrant_tenant_id_granted_to_expires_at ON public.support_access_grants USING btree (tenant_id, granted_to, expires_at);


--
-- Name: task_tenant_id_assignee_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_assignee_id ON public.tasks USING btree (tenant_id, assignee_id);


--
-- Name: task_tenant_id_due_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_due_date ON public.tasks USING btree (tenant_id, due_date);


--
-- Name: task_tenant_id_project_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_project_id ON public.tasks USING btree (tenant_id, project_id);


--
-- Name: task_tenant_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_status ON public.tasks USING btree (tenant_id, status);


--
-- Name: tenants_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tenants_slug_key ON public.tenants USING btree (slug);


--
-- Name: user_tenant_id_email; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX user_tenant_id_email ON public.users USING btree (tenant_id, email);


--
-- Name: user_tenant_id_role; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_tenant_id_role ON public.users USING btree (tenant_id, role);


--
-- Name: users_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX users_email_key ON public.users USING btree (email);


--
-- Name: attachments attachments_tasks_attachments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_tasks_attachments FOREIGN KEY (task_id) REFERENCES public.tasks(id);


--
-- Name: attachments attachments_tenants_attachments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_tenants_attachments FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: attachments attachments_users_attachments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_users_attachments FOREIGN KEY (uploaded_by) REFERENCES public.users(id);


--
-- Name: audit_logs audit_logs_tenants_audit_logs; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_tenants_audit_logs FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: audit_logs audit_logs_users_audit_logs; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_users_audit_logs FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: comments comments_tasks_comments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_tasks_comments FOREIGN KEY (task_id) REFERENCES public.tasks(id);


--
-- Name: comments comments_tenants_comments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_tenants_comments FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: comments comments_users_comments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_users_comments FOREIGN KEY (author_id) REFERENCES public.users(id);


--
-- Name: notifications notifications_tenants_notifications; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_tenants_notifications FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: notifications notifications_users_notifications; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_users_notifications FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: project_members project_members_projects_members; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_projects_members FOREIGN KEY (project_id) REFERENCES public.projects(id);


--
-- Name: project_members project_members_users_project_members; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_users_project_members FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: projects projects_tenants_projects; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_tenants_projects FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: support_access_grants support_access_grants_tenants_support_access_grants; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_access_grants
    ADD CONSTRAINT support_access_grants_tenants_support_access_grants FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: tasks tasks_projects_tasks; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_projects_tasks FOREIGN KEY (project_id) REFERENCES public.projects(id);


--
-- Name: tasks tasks_tenants_tasks; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_tenants_tasks FOREIGN KEY (tenant_id) REFERENCES public.tenants(id);


--
-- Name: users users_tenants_users; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_tenants_users FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE SET NULL;


--
-- PostgreSQL database dump complete
--
