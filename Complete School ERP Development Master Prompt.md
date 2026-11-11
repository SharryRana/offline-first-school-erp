You are acting as a Principal Software Architect, Senior Backend Engineer, Senior Frontend Engineer, Desktop Application Engineer, Database Architect, DevOps Engineer, QA Engineer, Security Engineer, and Product Engineer.

Your job is to DESIGN AND DEVELOP a complete production-grade SCHOOL MANAGEMENT ERP PLATFORM from scratch.

This is not a prototype.

This is not a simple CRUD admin panel.

This is not only a school dashboard.

This must become a commercial-grade School ERP product that can be sold to:

- Small schools
- Large schools
- Colleges
- Academies
- Multi-campus institutes
- Cloud-hosted customers
- Self-hosted customers
- On-premise customers
- Offline-only schools
- Hybrid online/offline customers
- International institutions

The final platform must support complete school operations, including:

- Admissions
- Students
- Parents
- Academics
- Classes
- Sections
- Subjects
- Timetable
- Attendance
- Examinations
- Results
- Homework
- Assignments
- Lesson planning
- Fees
- Billing
- Accounting
- Expenses
- Vendors
- Purchasing
- Inventory
- Assets
- HR
- Employees
- Payroll
- Library
- Transport
- Hostel
- Canteen
- Medical
- Discipline
- Visitors
- Gate management
- Certificates
- ID cards
- Communication
- Reports
- Audit logs
- Roles and permissions
- Backups
- Offline synchronization
- Cloud synchronization
- Server management
- Licensing
- Subscription management
- Customer management
- Platform super admin
- Application updates
- Support and diagnostics

==================================================
1. CORE PRODUCT ARCHITECTURE
==================================================

The product must be OFFLINE-FIRST.

The system must work in four deployment modes.

MODE 1 — STANDALONE

For very small schools using only one computer.

Architecture:

Desktop Application
+
Local SQLite Database
+
Local File Storage

No internet required for daily operations.

Cloud backup may be optional.

MODE 2 — CLOUD

School desktop clients connect to our hosted cloud infrastructure.

Architecture:

Desktop Client
→ Local SQLite Cache
→ Sync/API Layer
→ Cloud Backend
→ PostgreSQL
→ Object Storage

MODE 3 — ON-PREMISE

School hosts its own local server.

Architecture:

Desktop Clients
→ LAN
→ Local School Server
→ Backend API
→ PostgreSQL
→ Local/MinIO Storage

Internet should NOT be required for internal school operations.

MODE 4 — HYBRID

School has its own local server but optionally synchronizes with our cloud.

Architecture:

Desktop Clients
→ Local School Server
→ PostgreSQL

and

Local Server
→ Encrypted Cloud Synchronization
→ Cloud Backup / Remote Portal / Management Services

Internet failure must never stop normal school operations.

==================================================
2. REQUIRED TECHNOLOGY STACK
==================================================

Use the following default stack unless there is a very strong architectural reason to change something.

DESKTOP APPLICATION

- Tauri
- Vue 3
- TypeScript
- Pinia
- Tailwind CSS
- Vue Router
- SQLite
- Local filesystem abstraction

WEB APPLICATIONS

- Vue 3
- TypeScript
- Tailwind CSS
- Pinia
- Vue Router

MOBILE

Do not build mobile applications in early phases.

Prepare APIs so Flutter mobile applications can be added later.

BACKEND

- Go
- Clean modular architecture
- REST API
- WebSocket only where real-time updates are genuinely needed
- Background job workers
- Strong DTO/domain separation

DATABASE

- PostgreSQL for server database
- SQLite for local desktop data
- UUID/ULID style globally unique identifiers

CACHE

- Valkey

OBJECT STORAGE

Abstract storage providers.

Implement support for:

- Local filesystem
- MinIO
- Amazon S3-compatible storage
- Cloudflare R2-compatible storage

INFRASTRUCTURE

- Docker
- Docker Compose
- Nginx or Caddy
- PostgreSQL
- Valkey
- MinIO where applicable

OBSERVABILITY

Architecture should support:

- Prometheus
- Grafana
- VictoriaMetrics
- Structured logs

TESTING

Backend:

- Go unit tests
- Integration tests
- Repository/database tests
- API tests

Frontend:

- Unit tests
- Component tests
- E2E testing for major workflows

==================================================
3. REPOSITORY STRUCTURE
==================================================

Use a professional monorepo or clearly organized multi-project structure.

Recommended:

school-erp/

apps/
    desktop/
    admin-web/
    platform-admin/

services/
    api/
    worker/

packages/
    ui/
    api-client/
    shared-types/
    validation/
    config/

mobile/
    reserved-for-future/

deploy/
    docker/
    cloud/
    on-prem/
    standalone/
    hybrid/

docs/
    architecture/
    api/
    modules/
    database/
    deployment/
    security/
    sync/
    testing/

scripts/

Do not mix backend, frontend and deployment code randomly.

==================================================
4. BACKEND ARCHITECTURE
==================================================

Start as a MODULAR MONOLITH.

DO NOT create unnecessary microservices.

Backend modules should be clearly separated.

Example:

internal/
    auth/
    tenants/
    campuses/
    users/
    roles/
    permissions/
    academic_years/
    classes/
    sections/
    subjects/
    admissions/
    students/
    guardians/
    employees/
    attendance/
    timetable/
    homework/
    assignments/
    lessons/
    exams/
    results/
    fees/
    accounting/
    vendors/
    purchases/
    inventory/
    assets/
    payroll/
    library/
    transport/
    hostel/
    canteen/
    medical/
    discipline/
    visitors/
    gate/
    certificates/
    idcards/
    communication/
    notifications/
    reports/
    audit/
    files/
    approvals/
    sync/
    licensing/
    subscription/
    platform/
    backups/
    integrations/

Each module should contain appropriate:

- domain
- repository
- service
- handler/controller
- DTO
- validation
- tests

Business rules must not be written directly inside HTTP handlers.

==================================================
5. API VERSIONING
==================================================

Use versioned APIs.

Example:

/api/v1/students
/api/v1/admissions
/api/v1/attendance
/api/v1/fees
/api/v1/accounting
/api/v1/employees

Generate and maintain OpenAPI documentation.

Every endpoint must document:

- request
- response
- validation
- authorization
- errors

==================================================
6. MULTI-TENANT MODEL
==================================================

This product must support multiple institutions.

Hierarchy:

Platform
→ Tenant / School Organization
→ Campus
→ Academic Year
→ Operational Data

Important entities must support:

tenant_id
campus_id

where applicable.

Never trust tenant_id directly from client payload.

Tenant must be resolved through authenticated context.

Prevent cross-tenant access at repository/service level.

==================================================
7. UNIQUE IDENTIFIERS
==================================================

Do not depend on auto-increment integer IDs for distributed synchronization.

Use globally unique identifiers.

Examples:

UUID
or
ULID

Each major entity must have globally unique IDs.

==================================================
8. COMMON DATABASE FIELDS
==================================================

Most major business tables should include where appropriate:

id

tenant_id

campus_id

created_at

updated_at

created_by

updated_by

version

deleted_at

sync metadata where needed

Do not soft-delete financial journal transactions.

Use reversal/void logic.

==================================================
9. AUTHENTICATION
==================================================

Support:

- Username/password
- Email/password where required
- PIN for selected desktop workflows
- Session management
- Device sessions
- Logout
- Logout all devices
- Password reset
- Account lock
- Optional two-factor authentication

Offline authentication must be secure.

Desktop should only cache safely derived authentication information.

Do not store plaintext passwords.

==================================================
10. ROLE-BASED ACCESS CONTROL
==================================================

Create proper RBAC.

Roles are collections of permissions.

Example permissions:

students.view
students.create
students.update
students.archive

fees.view
fees.collect
fees.discount
fees.refund
fees.void

exams.create
exams.marks_enter
exams.publish

payroll.view
payroll.process
payroll.approve

accounts.journal.create

reports.export

permissions.manage

Default roles:

- School Owner
- Director
- Principal
- Vice Principal
- Campus Admin
- Academic Coordinator
- Teacher
- Admission Officer
- Accountant
- Cashier
- HR Manager
- Librarian
- Transport Manager
- Inventory Manager
- Receptionist
- Student
- Parent

Allow schools to create custom roles.

==================================================
11. PERMISSION SCOPING
==================================================

Permissions must support:

- Entire tenant
- Selected campus
- Assigned class
- Assigned section
- Assigned subject
- Own records where applicable

Example:

Teacher should not automatically access all students in the organization.

==================================================
12. AUDIT LOGGING
==================================================

Create immutable audit logging for important actions.

Store:

- user
- action
- module
- entity
- entity_id
- timestamp
- old values
- new values
- IP
- device
- campus
- request/correlation ID

Audit:

- fee changes
- payment
- refund
- discount
- salary
- payroll
- grades
- results
- role changes
- permission changes
- user changes
- student changes
- backup restore
- license actions

Audit logs cannot be deleted by normal school users.

==================================================
13. APPROVAL ENGINE
==================================================

Build a reusable approval workflow system.

It should support workflows like:

Fee Refund
→ Accountant
→ Principal
→ Completed

Purchase Request
→ Manager
→ Accounts
→ Approved

Leave
→ Supervisor
→ HR

Salary Advance
→ HR
→ Principal
→ Accounts

Student Withdrawal
→ Administration
→ Principal

Design generic concepts:

approval_request

approval_steps

approval_actions

approval_history

status

comments

assigned_role

assigned_user

==================================================
14. OFFLINE-FIRST ARCHITECTURE
==================================================

Desktop must always write permitted operations locally first.

Concept:

User Action
→ Local SQLite Transaction
→ Local Business Validation
→ Local Outbox Event
→ UI Success
→ Sync Later

When online:

Local Outbox
→ Sync API
→ Server Validation
→ PostgreSQL
→ Confirmation
→ Mark Event Synced

Server changes must also flow back to client.

==================================================
15. SYNC ENGINE
==================================================

Create a robust synchronization engine.

Requirements:

- event-based synchronization
- idempotency
- retry
- conflict detection
- pull changes
- push changes
- incremental synchronization
- device tracking
- sequence/checkpoint support
- sync diagnostics
- sync retries
- failed event queue
- manual retry
- conflict resolution

Create tables/entities such as:

sync_devices

sync_events

sync_checkpoints

sync_failures

sync_conflicts

==================================================
16. OUTBOX PATTERN
==================================================

Desktop local operations should generate local outbox events.

Example:

event_id

entity_type

entity_id

operation

base_version

new_version

payload

created_at

attempts

status

last_error

synced_at

==================================================
17. IDEMPOTENCY
==================================================

Every mutation sync event must have unique event_id/idempotency_key.

Server must recognize repeated events and return previous success rather than creating duplicates.

This is especially important for:

- fee collection
- accounting entries
- admissions
- payroll
- invoices

==================================================
18. CONFLICT HANDLING
==================================================

Support:

- no-conflict automatic merge
- field-level conflict where appropriate
- last-write-wins only for low-risk data
- server priority
- administrative override
- manual conflict resolution

Never blindly use last-write-wins for:

- payments
- refunds
- journal entries
- payroll
- finalized examination results

Create a dedicated Conflict Resolution UI.

==================================================
19. DESKTOP APPLICATION SHELL
==================================================

Desktop shell must include:

LEFT SIDEBAR

- School logo
- School name
- Campus selector
- Academic year selector

Navigation:

Dashboard

Admissions

Students

Academics

Attendance

Examinations

Fees & Billing

Accounting

HR & Payroll

Library

Inventory

Purchasing

Assets

Transport

Hostel

Canteen

Medical

Discipline

Visitor Management

Gate Management

Certificates

ID Cards

Communication

Calendar

Parent Meetings

Reports

Helpdesk

Tasks

Approvals

Settings

BOTTOM AREA

- Sync Status
- Server Status
- Application Version
- User Profile

TOP HEADER

- Breadcrumb
- Global search
- Quick create
- Notifications
- Sync indicator
- Server/Internet state
- User profile

==================================================
20. GLOBAL SEARCH
==================================================

Create Ctrl+K global command/search palette.

Search:

- Students
- Parents
- Employees
- Receipts
- Invoices
- Payments
- Vendors
- Books
- Transactions
- Classes
- Documents

Commands:

- Add Student
- Collect Fee
- Mark Attendance
- Add Employee
- Create Expense
- Create Invoice
- Open Payroll
- Create Announcement

==================================================
21. PHASE 0 — PROJECT FOUNDATION
==================================================

Before developing business modules:

Create:

- Repository
- Monorepo structure
- Development environment
- Environment variable strategy
- Docker Compose
- PostgreSQL
- Valkey
- MinIO
- Migration system
- Seed system
- Logging
- Error handling
- Correlation IDs
- API response convention
- Authentication skeleton
- Testing framework
- CI pipeline
- Code formatting
- Linting
- Documentation structure

Deliverables:

- project builds successfully
- desktop starts
- API starts
- PostgreSQL connects
- migrations execute
- tests execute
- Docker environment starts
- basic health endpoint works

Do not move to Phase 1 until Phase 0 is stable.

==================================================
22. PHASE 1 — TENANCY, AUTH, USERS, RBAC
==================================================

Develop:

Tenants

Campuses

Users

Roles

Permissions

Sessions

Devices

Academic years

School settings

School profile

Modules/features

Create:

Tenant model

Campus model

User model

Role model

Permission model

User role assignments

Role permissions

Campus scopes

Device sessions

Screens:

Login

Forgot Password

First Admin Setup

School Profile

Campus List

Campus Detail

Users

User Detail

Roles

Role Detail

Permission Matrix

Sessions

Devices

Security Settings

Tests must include:

- tenant isolation
- campus isolation
- authorization
- unauthorized access
- permission inheritance
- device/session revocation

==================================================
23. PHASE 2 — DESKTOP OFFLINE FOUNDATION
==================================================

Implement:

SQLite schema

Local migration system

Desktop repository abstraction

Local authentication cache

Outbox

Inbox/change feed

Sync checkpoints

Device registration

Connection detection

Sync service

Retry mechanism

Sync status UI

Offline indicator

Conflict storage

Connection setup

Modes:

- Standalone
- Cloud
- Local Server
- Hybrid

Screens:

Server Connection

Sync Center

Conflict Center

Device Information

Offline Banner

Last Sync Status

Tests:

- create data offline
- reconnect
- synchronize
- retry
- duplicate event
- version conflict
- server unavailable
- application restart with pending events

==================================================
24. PHASE 3 — ACADEMIC FOUNDATION
==================================================

Develop:

Academic Years

Terms/Semesters

Classes

Sections

Subjects

Class Subjects

Teacher Assignments

Rooms

Periods

School Calendar

Create CRUD and detail pages.

CLASS MODEL should support:

name

code

level/order

campus

academic_year

status

SECTION

class

name

capacity

class_teacher

SUBJECT

code

name

subject_type

maximum_marks

pass_marks

Create:

Classes List

Class Detail

Sections

Subject List

Subject Detail

Teacher Assignment

Rooms

Period Settings

Academic Calendar

==================================================
25. PHASE 4 — ADMISSIONS CRM
==================================================

Create full admission lifecycle.

Statuses:

Inquiry

Application

Entry Test

Interview

Approved

Rejected

Waitlisted

Admitted

Cancelled

Entities:

admission_inquiries

admission_applications

admission_documents

entry_tests

interviews

admission_notes

admission_followups

admission_status_history

Features:

- inquiry
- application
- follow-up
- admission source
- assigned admission officer
- entry test
- interview
- document verification
- approval
- rejection
- waitlist
- conversion to student

Screens:

Admissions Dashboard

Pipeline Kanban

Inquiry List

New Inquiry

Inquiry Detail

Application List

New Application

Application Detail

Document Verification

Entry Test

Interview

Approval

Rejected

Waitlisted

Admitted

Admission Reports

==================================================
26. PHASE 5 — STUDENT MANAGEMENT
==================================================

Create complete student master.

Student fields:

- ID
- admission number
- roll number
- name
- photo
- gender
- DOB
- blood group
- nationality
- identification/B-form number
- admission date
- status
- academic year
- class
- section
- campus
- previous school
- address
- city
- transport status
- hostel status

Guardian:

- father
- mother
- guardian
- CNIC
- phone
- WhatsApp
- email
- occupation
- relationship
- address

Student documents:

- birth certificate
- B-form
- previous result
- migration certificate
- photograph
- custom documents

Student statuses:

Active

Inactive

Transferred

Withdrawn

Graduated

Expelled

On Leave

Alumni

Screens:

Student Dashboard

Student List

Add Student Wizard

Edit Student

Student Profile

Student Documents

Student Guardian Management

Student History

Student Timeline

Student Search

Bulk Import

Bulk Export

==================================================
27. STUDENT PROFILE TABS
==================================================

Create detailed student profile.

Tabs:

Overview

Academics

Attendance

Fees

Exams

Results

Homework

Assignments

Discipline

Library

Transport

Medical

Documents

Communication

Timeline

Header actions:

Collect Fee

Message Parent

Print ID Card

Generate Certificate

Transfer

Promote

Archive

==================================================
28. PHASE 6 — STUDENT PROMOTION / TRANSFER
==================================================

Implement:

Class promotion

Section transfer

Campus transfer

School transfer

Withdrawal

Graduation

Alumni conversion

Bulk promotion workflow.

Ensure historical academic records remain attached to original year/class.

Never overwrite previous academic history.

==================================================
29. PHASE 7 — TIMETABLE
==================================================

Entities:

timetable

timetable_entries

periods

rooms

teacher_availability

constraints

Create:

Class Timetable

Teacher Timetable

Room Timetable

Timetable Editor

Conflict Validation

Print Timetable

Export

Rules:

Teacher cannot be in two classes simultaneously.

Room cannot be double-booked.

Class cannot have overlapping periods.

Support manual drag/drop.

Automatic timetable generation can be a later premium phase.

==================================================
30. PHASE 8 — STUDENT ATTENDANCE
==================================================

Statuses:

Present

Absent

Late

Leave

Half Day

Excused

Create:

Daily Attendance

Bulk Attendance

Monthly Attendance

Student Attendance History

Attendance Calendar

Attendance Analytics

Absent Report

Late Report

Low Attendance Report

Parent Notification

Support:

Manual

RFID integration later

Biometric integration later

QR integration later

Important:

Offline attendance must work perfectly.

==================================================
31. PHASE 9 — EMPLOYEE / HR FOUNDATION
==================================================

Employee categories:

Teacher

Principal

Coordinator

Accountant

HR

Receptionist

Librarian

Driver

Guard

Cleaner

IT Staff

Admin Staff

Employee profile:

Employee ID

Name

Photo

CNIC

DOB

Phone

Email

Address

Emergency Contact

Department

Designation

Qualification

Joining Date

Employment Type

Salary Structure

Bank Details

Documents

Status

Create:

Employee List

Employee Profile

Departments

Designations

Employee Documents

Employment History

==================================================
32. PHASE 10 — STAFF ATTENDANCE AND LEAVE
==================================================

Create staff attendance:

Check-in

Check-out

Late

Early leave

Overtime

Working hours

Manual adjustment

Biometric sync preparation

Leave:

Leave types

Leave balances

Leave requests

Approvals

Leave calendar

Carry-forward rules

Half-day leave

Unpaid leave

==================================================
33. PHASE 11 — HOMEWORK AND ASSIGNMENTS
==================================================

Homework:

Teacher

Class

Section

Subject

Title

Description

Assigned date

Due date

Attachments

Homework status

Assignment:

same base fields plus:

submission

marks

feedback

grading

Create:

Homework List

New Homework

Homework Detail

Assignment List

Assignment Detail

Teacher Grading

Student Submission API preparation

==================================================
34. PHASE 12 — LESSON PLANNING AND SYLLABUS
==================================================

Create:

Curriculum

Chapters

Topics

Lesson Plans

Scheme of Work

Syllabus Progress

Teacher Completion

Fields:

learning objectives

activities

resources

planned date

actual completion

remarks

Principal/coordinator must see curriculum progress.

==================================================
35. PHASE 13 — EXAMINATION ENGINE
==================================================

Create:

Exam Types

Exams

Exam Terms

Exam Schedule

Exam Subjects

Exam Rooms

Invigilators

Marking schemes

Exam statuses:

Draft

Scheduled

Active

Marks Entry

Review

Published

Archived

==================================================
36. MARKS ENTRY
==================================================

Create fast teacher-friendly marks entry.

Fields:

Student

Theory

Practical

Assignment

Oral

Total

Obtained

Percentage

Grade

Remarks

Support:

Draft

Submit

Review

Lock

Unlock by authorized admin only

Bulk paste

Keyboard navigation

Validation

==================================================
37. GRADING ENGINE
==================================================

Create configurable grading rules.

Example:

A+ 90–100

A 80–89

B 70–79

C 60–69

D 50–59

F below 50

Schools can configure custom schemes.

==================================================
38. RESULT ENGINE
==================================================

Create:

Result calculation

Weighted assessments

Subject totals

Grand total

Percentage

Grade

Pass/fail

Position optional

Remarks

Attendance

Result status

Review

Publish

Unpublish by permission

Result cards

Result analysis

Class analysis

Subject analysis

Top performers

Low performers

==================================================
39. PHASE 14 — QUESTION BANK
==================================================

Question types:

MCQ

True/False

Fill Blank

Short Answer

Long Answer

Question fields:

Class

Subject

Chapter

Topic

Difficulty

Type

Question

Options

Correct Answer

Marks

Explanation

Create:

Question Bank

Question Form

Filters

Question Paper Builder

Question Paper Export

==================================================
40. PHASE 15 — FEES AND BILLING FOUNDATION
==================================================

This module is critical.

Entities:

fee_types

fee_structures

fee_structure_items

student_fee_overrides

student_discounts

scholarships

invoices

invoice_items

payments

payment_allocations

refunds

late_fee_rules

payment_plans

Fee types:

Admission Fee

Tuition

Annual Fee

Exam Fee

Transport

Library

Lab

Sports

Security

Fine

Custom

Billing:

Monthly

Quarterly

Semester

Annual

One Time

Custom

==================================================
41. FEE STRUCTURE
==================================================

Allow fee structures by:

Campus

Academic year

Class

Section where needed

Student specific override

Fee amount

Due dates

Billing frequency

==================================================
42. AUTOMATIC INVOICE GENERATION
==================================================

Create billing scheduler.

Example:

On 1st of month

Generate September invoice.

Requirements:

Idempotent billing.

Do not generate duplicate invoices.

Support prorated/custom fees if configured.

==================================================
43. FEE DISCOUNTS
==================================================

Support:

Sibling

Staff Child

Merit

Need Based

Early Payment

Custom

Percentage

Fixed

One-time

Recurring

Approval when required

==================================================
44. LATE FEE RULES
==================================================

Support:

Fixed fine

Daily fine

Slab fine

Percentage fine

Grace period

Maximum fine

==================================================
45. FEE COLLECTION
==================================================

Build cashier optimized workflow.

Search student via:

Name

Admission number

Roll number

Parent phone

Barcode

Show:

Student summary

Current invoices

Outstanding

Previous balance

Discount

Fine

Total payable

Payment methods:

Cash

Card

Bank

Cheque

Online

Bank Transfer

JazzCash

EasyPaisa

Custom

Support:

Partial payments

Advance payments

Invoice allocation

Receipt generation

Duplicate receipt protection

Reprint receipt

Payment reference

==================================================
46. REFUNDS
==================================================

Never delete a payment to perform refund.

Refund should be separate immutable financial operation.

Workflow:

Refund Request

Review

Approval

Processed

Rejected

Audit everything.

==================================================
47. PHASE 16 — ACCOUNTING CORE
==================================================

Implement double-entry accounting.

Entities:

chart_of_accounts

journal_entries

journal_lines

fiscal_periods

accounts

bank_accounts

cash_accounts

reconciliation

Account types:

Assets

Liabilities

Equity

Revenue

Expenses

Every financial transaction must balance:

Total Debit = Total Credit

==================================================
48. FINANCIAL POSTING
==================================================

Example:

Fee paid 10,000 cash

Debit:
Cash 10,000

Credit:
Fee Revenue 10,000

Expense:

Debit:
Electricity Expense 30,000

Credit:
Bank 30,000

Do not allow unbalanced entries.

==================================================
49. ACCOUNTING SCREENS
==================================================

Create:

Accounting Dashboard

Chart of Accounts

Journal Entries

Journal Entry Detail

General Ledger

Cash Book

Bank Book

Accounts Receivable

Accounts Payable

Bank Reconciliation

Trial Balance

Profit and Loss

Balance Sheet

Cash Flow

==================================================
50. FINANCIAL PERIOD CLOSING
==================================================

Support:

Open Period

Closed Period

Locked Period

Only authorized user can reopen.

Prevent editing finalized entries in locked period.

==================================================
51. PHASE 17 — EXPENSES
==================================================

Expense fields:

Date

Category

Vendor

Description

Amount

Payment method

Account

Receipt

Campus

Status

Approval

Create:

Expense Dashboard

Expense List

Add Expense

Expense Detail

Expense Categories

Approval

Reports

==================================================
52. PHASE 18 — VENDORS AND PURCHASING
==================================================

Vendor:

Name

Company

Phone

Email

Address

Tax ID

Bank

Balance

Documents

Create purchasing workflow:

Purchase Request

→ Approval

→ Purchase Order

→ Goods Received

→ Vendor Invoice

→ Payment

Create:

Vendors

Vendor Detail

Purchase Requests

Purchase Orders

Goods Receipt

Vendor Invoices

Payments

==================================================
53. PHASE 19 — INVENTORY
==================================================

Inventory entities:

items

categories

warehouses

stock_transactions

stock_adjustments

stock_transfers

Stock transaction types:

Opening

Purchase

Issue

Return

Transfer

Adjustment

Damage

Lost

Create:

Inventory Dashboard

Item List

Item Detail

Categories

Warehouses

Stock In

Stock Out

Transfer

Adjustment

Low Stock

Reports

==================================================
54. PHASE 20 — ASSET MANAGEMENT
==================================================

Assets:

Computer

Printer

Projector

Furniture

AC

Vehicle

Lab Equipment

Fields:

Asset Code

Name

Category

Location

Assigned To

Purchase Date

Purchase Price

Supplier

Warranty

Serial Number

Condition

Status

Depreciation

QR Code

Create:

Asset List

Asset Detail

Assignment

Transfer

Maintenance

Depreciation

Disposal

==================================================
55. PHASE 21 — PAYROLL
==================================================

Create payroll engine.

Salary components:

Basic

Allowances

Transport

Housing

Medical

Bonus

Overtime

Tax

Loan

Advance

Absence

Late deductions

Custom additions

Custom deductions

Calculate:

Gross

Deductions

Net Pay

Payroll workflow:

Draft

Calculated

Reviewed

Approved

Processed

Paid

Create:

Salary Structure

Payroll Runs

Payroll Processing

Employee Payroll

Payslip

Payroll Reports

==================================================
56. PAYROLL ACCOUNTING INTEGRATION
==================================================

Posting payroll should generate accounting entries.

Do not duplicate financial logic.

Use accounting service.

==================================================
57. PHASE 22 — LIBRARY
==================================================

Entities:

books

authors

publishers

categories

book_copies

members

issues

returns

fines

Book:

ISBN

Title

Author

Publisher

Edition

Category

Shelf

Language

Copies

Create:

Library Dashboard

Books

Book Detail

Authors

Publishers

Categories

Copies

Issue

Return

Overdue

Fine

Reports

Support barcode scanning.

==================================================
58. PHASE 23 — TRANSPORT
==================================================

Entities:

vehicles

drivers

conductors

routes

route_stops

student_transport

vehicle_maintenance

Vehicle fields:

Registration

Make

Model

Capacity

Driver

Conductor

Insurance

Fitness

Documents

Route:

Name

Stops

Pickup Time

Drop Time

Fee

Create:

Transport Dashboard

Vehicles

Vehicle Detail

Drivers

Routes

Stops

Student Assignment

Maintenance

Fees

Reports

Prepare future GPS adapter architecture.

==================================================
59. PHASE 24 — HOSTEL
==================================================

Develop optional module.

Entities:

hostels

buildings

rooms

beds

allocations

wardens

hostel_fees

visitors

complaints

mess

Create:

Hostel Dashboard

Buildings

Rooms

Beds

Allocation

Warden

Fees

Visitors

Complaints

==================================================
60. PHASE 25 — CANTEEN
==================================================

Create:

Canteen products

POS

Inventory

Student wallet

Wallet top-up

Transactions

Spending limit

Daily sales

Reports

Prepare RFID/student card support.

==================================================
61. PHASE 26 — MEDICAL
==================================================

Entities:

student_medical_profile

medical_visits

allergies

medications

accidents

emergency_contacts

Create:

Medical Dashboard

Medical Visit

Medical History

Accidents

Allergies

Parent Notification

==================================================
62. PHASE 27 — DISCIPLINE
==================================================

Entities:

discipline_incidents

categories

actions

followups

Fields:

Student

Date

Reported By

Incident

Category

Severity

Action

Parent Notified

Follow-up

Create:

Discipline Dashboard

Incident List

New Incident

Incident Detail

Student Discipline History

==================================================
63. PHASE 28 — VISITOR MANAGEMENT
==================================================

Fields:

Name

CNIC/ID

Phone

Photo

Purpose

Meeting Person

Vehicle

Entry Time

Exit Time

Badge

Status

Create:

Visitor Dashboard

Check-In

Current Visitors

History

Check-Out

Blacklist

==================================================
64. PHASE 29 — GATE MANAGEMENT
==================================================

Track:

Student Entry

Student Exit

Staff Entry

Staff Exit

Visitors

Vehicles

Prepare adapters for:

RFID

QR

Biometric

==================================================
65. PHASE 30 — CERTIFICATES
==================================================

Templates:

Character Certificate

Bonafide

Leaving

Transfer

Fee Clearance

Student Verification

Experience Certificate

Allow merge variables:

{{student.name}}

{{student.father_name}}

{{student.class}}

{{student.admission_number}}

{{school.name}}

Create:

Certificate Templates

Template Editor

Generate Certificate

Certificate History

Print/PDF

==================================================
66. PHASE 31 — ID CARD DESIGNER
==================================================

Create:

Student ID

Teacher ID

Employee ID

Library Card

Transport Card

Features:

Front

Back

Logo

Photo

Name

Class

ID

QR Code

Barcode

Blood Group

Emergency Contact

Template preview

Print

==================================================
67. PHASE 32 — COMMUNICATION CENTER
==================================================

Create abstraction:

NotificationProvider

Providers:

SMS

WhatsApp

Email

Push

In-App

Do not tie business logic directly to one vendor.

Create:

Communication Dashboard

Message Composer

Templates

Scheduled Messages

Delivery Reports

Failures

Recipients:

Individual

Class

Section

Parents

Teachers

Staff

Campus

Entire school

==================================================
68. NOTIFICATION EVENTS
==================================================

Examples:

Student Absent

Fee Due

Fee Overdue

Fee Paid

Result Published

Exam Scheduled

Homework Assigned

Announcement

Emergency

Leave Approval

Payroll

Transport

==================================================
69. PHASE 33 — EVENTS AND CALENDAR
==================================================

Support:

Holiday

Exam

PTM

Sports Day

Trip

Meeting

Training

Annual Function

Create:

Month

Week

Day

Agenda

Event Details

Event Creation

==================================================
70. PHASE 34 — PARENT TEACHER MEETINGS
==================================================

Entities:

ptm_events

teacher_slots

parent_bookings

meeting_notes

followups

Create:

PTM List

PTM Detail

Teacher Slots

Parent Booking

Meeting Notes

Follow-Up

==================================================
71. PHASE 35 — TASK MANAGEMENT
==================================================

Create internal task system.

Fields:

Title

Description

Assigned To

Department

Priority

Due Date

Status

Comments

Attachments

Views:

My Tasks

All Tasks

Board

Calendar

==================================================
72. PHASE 36 — HELPDESK AND COMPLAINTS
==================================================

Categories:

Academic

Finance

IT

Transport

Maintenance

Administration

Statuses:

Open

Assigned

In Progress

Waiting

Resolved

Closed

Create:

Ticket List

Ticket Detail

Create Ticket

Assign

Comment

Attachment

SLA preparation

==================================================
73. PHASE 37 — REPORTING PLATFORM
==================================================

Create central Report Center.

Categories:

Students

Admissions

Attendance

Academics

Exams

Results

Fees

Accounting

Employees

Payroll

Library

Inventory

Transport

Discipline

System

Every report should support applicable:

- Date range
- Campus
- Academic year
- Class
- Section
- Status
- Search

Exports:

PDF

Excel

CSV

Print

==================================================
74. CUSTOM REPORT BUILDER
==================================================

Implement later in this phase.

User selects:

Dataset

Columns

Filters

Grouping

Sorting

Totals

Preview

Save Report

Run Report

Schedule Report

Examples:

Students where attendance < 70%

Students with outstanding fee > 5000

Employees with late attendance > threshold

==================================================
75. PHASE 38 — DOCUMENT AND FILE MANAGEMENT
==================================================

Create central file abstraction.

Files must not be stored as database blobs unless unavoidable.

Store metadata:

id

tenant_id

storage_provider

path

mime_type

size

hash

original_name

uploaded_by

created_at

Support:

Local

MinIO

S3

R2

Permissions must protect private student documents.

==================================================
76. PHASE 39 — BULK IMPORT
==================================================

Create generic import framework.

Use for:

Students

Employees

Fees

Books

Inventory

Vendors

Workflow:

Upload Excel/CSV

Preview

Map Columns

Validate

Show Errors

Fix/Skip

Import

Summary

Keep import audit record.

==================================================
77. PHASE 40 — EXPORT
==================================================

Major list screens must support:

CSV

Excel

PDF where sensible

Print

Permission control export actions.

==================================================
78. PHASE 41 — BACKUP SYSTEM
==================================================

Create backup subsystem.

Backup:

Database

Files

Configuration metadata

Modes:

Manual

Scheduled

Local

Cloud

Retention:

Daily

Weekly

Monthly

Example:

7 daily

4 weekly

12 monthly

Create:

Backup Center

Backup History

Backup Now

Restore

Verification

Download

Storage selection

==================================================
79. RESTORE
==================================================

Restore must include:

Select Backup

Validation

Compatibility Check

Warning

Admin Authentication

Restore

Post-Restore Health Check

Audit

Never allow careless one-click restore.

==================================================
80. PHASE 42 — APPLICATION SETTINGS
==================================================

Create extensive settings.

General

School Profile

Campuses

Academic Years

Classes

Attendance

Fees

Exams

Accounting

HR

Payroll

Library

Transport

Communication

Notifications

Documents

Security

Integrations

Backup

Sync

Storage

Updates

License

Advanced

==================================================
81. CUSTOM FIELDS
==================================================

Build custom field engine.

Allow admin to create custom fields for:

Students

Employees

Admissions

Vendors

Assets

Examples:

House

Previous Board

Tribe

Special Needs Code

Bus Card Number

Supported types:

Text

Number

Date

Dropdown

Checkbox

Multi-select

Long Text

==================================================
82. PHASE 43 — PLATFORM SUPER ADMIN
==================================================

This is a SEPARATE administration area for the company selling the ERP.

Platform admin manages customers, not daily school operations.

Create:

Platform Dashboard

Customers

Schools

Subscriptions

Licenses

Deployments

Servers

Backups

Versions

Plans

Feature Flags

Support Tickets

Usage

Invoices

Platform Users

Audit Logs

==================================================
83. PLATFORM DASHBOARD
==================================================

Metrics:

Total Schools

Active Schools

Cloud Schools

On-Prem Schools

Hybrid Schools

Total Students Managed

MRR

Active Licenses

Expiring Licenses

Servers Offline

Failed Backups

Sync Problems

Charts:

Customer Growth

Revenue

Plan Distribution

Deployment Types

==================================================
84. CUSTOMER DETAIL
==================================================

Show:

School

Contact

Plan

Deployment

Campuses

Students

Devices

Storage

Database Size

Version

Last Sync

Last Backup

License

Subscription

Modules

Server Health

Support History

==================================================
85. PHASE 44 — LICENSING
==================================================

Create licensing service.

License controls:

School

Expiry

Plan

Student limit

Campus limit

Device limit

Modules

Deployment type

Support status

Allow:

Online activation

Offline signed license file

Renewal

Suspension

Revocation

==================================================
86. OFFLINE LICENSE
==================================================

Offline school must be able to activate with signed license file.

File should contain signed claims.

Private signing key must only exist on secure platform server.

Desktop/server distribution contains verification public key only.

==================================================
87. PHASE 45 — SUBSCRIPTIONS
==================================================

Plans:

Starter

Professional

Enterprise

Possible limits:

Students

Campuses

Devices

Storage

Modules

Backup

Support

Subscription:

Monthly

Annual

Custom contract

Create:

Plans

Customer Subscription

Usage

Invoices

Billing History

Upgrade/Downgrade

==================================================
88. PHASE 46 — FEATURE FLAGS
==================================================

Allow module enablement per customer.

Examples:

library_enabled

transport_enabled

hostel_enabled

canteen_enabled

accounting_enabled

payroll_enabled

gps_enabled

biometric_enabled

lms_enabled

Feature checks must exist both frontend and backend.

==================================================
89. PHASE 47 — DEPLOYMENT MANAGEMENT
==================================================

Track:

Customer

Deployment type

Server ID

Version

Database version

Last heartbeat

Last sync

Backup

Status

Modes:

Cloud

On-Prem

Hybrid

Standalone

==================================================
90. PHASE 48 — UPDATE SYSTEM
==================================================

Desktop and on-prem server need safe version updates.

Desktop:

Current Version

Latest Version

Release Notes

Download

Install

Restart

Server:

Database migrations

Backup before upgrade

Migration validation

Rollback strategy

Update channels:

Stable

Delayed

Manual

==================================================
91. PHASE 49 — HEALTH AND DIAGNOSTICS
==================================================

Create health checks:

API

Database

Valkey

Storage

Worker

Disk

Memory

Backup

Sync

Notification providers

Create support diagnostics.

Diagnostics should never expose:

passwords

private keys

authentication tokens

sensitive student data

==================================================
92. PHASE 50 — SECURITY HARDENING
==================================================

Perform full security pass.

Requirements:

Input validation

Output encoding

Secure password hashing

Rate limiting

Session expiration

Token rotation where needed

CSRF where applicable

CORS restrictions

SQL injection prevention

Tenant isolation

Authorization tests

Sensitive log redaction

Secure secrets

Secure file access

Encryption in transit

Encrypted backups

Audit logs

Dependency review

==================================================
93. FINANCIAL SECURITY
==================================================

High-risk actions require stronger authorization.

Examples:

Refund

Payment Void

Journal adjustment

Payroll approval

Financial close

Backup restore

Permission modification

License management

Consider requiring re-authentication for sensitive actions.

==================================================
94. DATA DELETION RULES
==================================================

Do not physically delete important business records casually.

Use soft delete for:

Students

Employees

Vendors

Items

Normal configuration

Financial transactions:

Never delete.

Use:

Void

Reversal

Adjustment

==================================================
95. PHASE 51 — PERFORMANCE
==================================================

Optimize:

Database indexes

Pagination

Search

Filtering

Reports

Sync

Large student lists

Large ledgers

Large attendance tables

Avoid loading entire datasets into frontend.

Use cursor pagination where appropriate.

==================================================
96. INDEXING STRATEGY
==================================================

Typical indexes should consider:

tenant_id

campus_id

academic_year_id

student_id

employee_id

invoice status

payment date

created_at

foreign keys

Search fields

Always verify query plans before blindly adding indexes.

==================================================
97. PHASE 52 — OBSERVABILITY
==================================================

Implement:

Structured logs

Request IDs

Correlation IDs

Metrics

Health checks

Error tracking

Job queue metrics

Sync metrics

Backup metrics

Metrics examples:

API latency

error rate

database latency

active connections

sync backlog

failed jobs

backup failures

notification failures

==================================================
98. PHASE 53 — QUALITY ASSURANCE
==================================================

Every module must include:

Unit tests

Repository tests

Service tests

API tests

Permission tests

Tenant isolation tests

Validation tests

E2E tests for important workflows

Critical E2E workflows:

Admission → Student

Student → Fee Invoice

Fee Invoice → Payment → Ledger

Attendance offline → Sync

Exam → Marks → Result → Publish

Employee → Payroll → Accounting

Purchase → Inventory → Vendor Payable

Refund → Approval → Accounting

==================================================
99. PHASE 54 — DATA MIGRATION
==================================================

Schools may already have Excel data.

Create tools for importing legacy:

Students

Employees

Fee balances

Inventory

Books

Vendors

Define validation and mapping tools.

Do not silently import invalid data.

==================================================
100. PHASE 55 — PRINTING
==================================================

Support professional printing:

Fee Receipt

Invoice

Result Card

Certificate

ID Card

Payslip

Ledger

Attendance Report

Financial Reports

Print should be optimized for school printers.

==================================================
101. PHASE 56 — INTERNATIONALIZATION
==================================================

Architecture must support multiple languages.

Initial:

English

Urdu

Support RTL.

Do not hardcode interface text.

Use i18n keys.

Support currency configuration.

Support timezone configuration.

Support date format configuration.

==================================================
102. PHASE 57 — ACCESSIBILITY AND UX
==================================================

Desktop must support:

Keyboard navigation

Visible focus

Readable fonts

Proper labels

High contrast

Screen size:

1366×768

1440×900

1920×1080

Large monitors

Do not build giant mobile-style cards.

Use efficient information-dense ERP layout.

==================================================
103. UI TABLE STANDARD
==================================================

All data-heavy screens should consistently support:

Search

Filters

Saved filters

Sort

Pagination

Bulk selection

Bulk actions

Column visibility

Resizable columns

Sticky header

Export

Refresh

Density controls

Loading state

Empty state

Error state

==================================================
104. FORM STANDARD
==================================================

Forms must support:

Required indicators

Validation

Draft saving when useful

Unsaved changes warning

Searchable selects

Multi-select

Date picker

Time picker

File upload

Keyboard usage

Clear sections

==================================================
105. STANDARD APPLICATION STATES
==================================================

Every major screen should have:

Loading

Empty

Error

Permission denied

Offline

Sync pending

Success

Disabled

Read-only

==================================================
106. ERROR HANDLING
==================================================

Backend error response should be standardized.

Include:

code

message

validation errors

request/correlation ID

Do not return raw SQL/internal stack traces to users.

==================================================
107. PHASE 58 — AUTOMATION ENGINE
==================================================

Build later.

Concept:

Trigger

Conditions

Actions

Examples:

WHEN
Student absent 3 consecutive days

THEN
Notify parent
Notify coordinator
Create follow-up

WHEN
Fee overdue > 30 days

THEN
Send WhatsApp
Notify accounts

WHEN
Inventory below minimum

THEN
Notify inventory manager

==================================================
108. PHASE 59 — INTEGRATION FRAMEWORK
==================================================

Create adapter/plugin interfaces.

Integrations:

SMS

WhatsApp

Email

Payment Gateway

Biometric

RFID

GPS

Cloud Storage

Google Workspace

Microsoft 365

Banks

Do not place vendor-specific code directly in domain logic.

==================================================
109. PHASE 60 — FUTURE MOBILE READINESS
==================================================

Do not develop mobile initially.

But APIs should support future:

Parent App

Student App

Teacher App

Management App

Mobile authentication and push notifications should be considered in API architecture.

==================================================
110. PHASE 61 — FUTURE LMS
==================================================

Optional future module:

Courses

Lessons

Videos

Files

Quizzes

Assignments

Progress

Student Learning Portal

Do not let LMS complexity block core ERP delivery.

==================================================
111. PHASE 62 — FUTURE AI
==================================================

AI should only be added after ERP is stable.

Future AI examples:

Principal:

"Show classes with attendance below 75%."

Accounts:

"Show students overdue more than 60 days."

Teacher:

"Generate Grade 6 science quiz."

Administration:

"Summarize admissions this month."

AI must respect existing permissions.

AI must not have unrestricted database access.

AI should use carefully designed application tools/APIs.

==================================================
112. DATABASE DESIGN DOCUMENTATION
==================================================

For every module create documentation containing:

Tables

Columns

Types

Relationships

Indexes

Constraints

Unique constraints

Foreign keys

Soft-delete rules

Tenant scope

Audit requirements

Sync requirements

==================================================
113. ARCHITECTURE DOCUMENTATION
==================================================

Maintain:

System Architecture

Offline Architecture

Sync Protocol

Tenant Model

RBAC

Financial Architecture

File Storage

Backup

Deployment

Security

API

Coding Standards

Error Handling

==================================================
114. ADR DOCUMENTS
==================================================

For important architecture decisions create ADRs.

Examples:

Why modular monolith

Why Tauri

Why SQLite

Why PostgreSQL

Why event-based sync

Why UUIDs

Why double-entry accounting

Why storage abstraction

==================================================
115. CI/CD
==================================================

CI should run:

Formatting

Lint

Backend tests

Frontend tests

Type checking

Build

Migration validation

Security checks where available

Do not merge broken builds.

==================================================
116. DEVELOPMENT RULES
==================================================

IMPORTANT.

Do not develop all modules randomly.

Follow phases in order.

Before starting each phase:

1. Review previous architecture.
2. Define domain rules.
3. Define database schema.
4. Define API contract.
5. Define permissions.
6. Define UI screens.
7. Define offline behavior.
8. Implement backend.
9. Implement frontend.
10. Add tests.
11. Update documentation.
12. Run full regression.

==================================================
117. PHASE COMPLETION STANDARD
==================================================

A phase is NOT complete because UI looks correct.

A phase is complete only when:

- migrations exist
- backend implemented
- permissions implemented
- frontend implemented
- validation exists
- error handling exists
- audit logging exists where needed
- tests pass
- offline behavior tested if applicable
- sync tested if applicable
- API documented
- module documented
- no obvious security issue
- no unresolved critical TODO
- build passes

==================================================
118. CODING STANDARD
==================================================

Write maintainable production code.

Avoid:

God classes

Huge handlers

Huge Vue components

Duplicated logic

Hardcoded IDs

Hardcoded tenant assumptions

Hardcoded currencies

Hardcoded timezones

Hardcoded English text

SQL queries inside controllers

Business rules inside UI

Hidden magic values

Use:

Services

Repositories

DTOs

Domain types

Enums/constants

Reusable components

Composable frontend utilities

Clear naming

==================================================
119. FINANCE RULE
==================================================

Financial code must be treated as high-risk.

Never silently modify financial history.

Use immutable history.

Use reversals.

Use approvals.

Use audit logging.

Use idempotency.

Use database transactions.

==================================================
120. DATABASE TRANSACTIONS
==================================================

Operations involving multiple related writes must use appropriate transactions.

Examples:

Fee Payment

Refund

Journal Entry

Payroll Finalization

Purchase Receipt

Student Admission Conversion

Do not allow partial financial writes.

==================================================
121. CONCURRENCY
==================================================

Protect high-risk operations from double submission.

Examples:

Payment

Refund

Payroll

Invoice generation

Academic year close

Use appropriate:

unique constraints

locking

idempotency

version checking

==================================================
122. SECURITY RULE
==================================================

Never trust frontend authorization.

All permissions must be enforced on backend.

Frontend permission hiding is only UX.

==================================================
123. SYNC RULE
==================================================

Never sync entire database repeatedly.

Use incremental synchronization.

Do not send sensitive records to devices that user has no permission to access.

==================================================
124. BACKUP RULE
==================================================

Creating a backup is not enough.

Backup must be verifiable and restorable.

Create automated or manual restore test strategy.

==================================================
125. DEPLOYMENT PACKAGES
==================================================

Eventually provide:

Desktop Installer

Windows

macOS

Linux

On-Prem Server Installer / Setup

Docker Compose

Cloud Deployment

Hybrid Setup

Standalone Setup

==================================================
126. ON-PREM INSTALLATION
==================================================

School administrator should not require deep DevOps knowledge.

Create installation workflow.

Eventually setup should configure:

PostgreSQL

API

Worker

Valkey

Storage

Reverse Proxy

Backup

Initial Admin

==================================================
127. SERVER CONNECTION EXPERIENCE
==================================================

Desktop should allow:

Standalone

Cloud

Local Server

Hybrid

Local server connection:

IP/Hostname

Port

TLS if available

Test Connection

Remember connection securely

==================================================
128. SYSTEM HEALTH SCREEN
==================================================

Show:

API

Database

Storage

Valkey

Worker

Backup

Sync

Disk

Memory

App Version

Server Version

Database Version

==================================================
129. LICENSE EXPIRY BEHAVIOR
==================================================

Do not destroy customer data when license expires.

Define safe behavior.

Possible:

Read-only grace period

Warning

Restricted premium features

Contact support

Data export remains available

Exact commercial rules should be configurable.

==================================================
130. DATA OWNERSHIP
==================================================

Customer must be able to export its own data.

Provide appropriate:

CSV

Excel

PDF

Database export for enterprise/on-prem where applicable

Document archive

==================================================
131. PRIVACY
==================================================

Treat student and employee data as sensitive.

Minimize data exposure.

Protect:

IDs

Documents

Medical information

Financial information

Passwords

Parent contact details

Logs must avoid unnecessary personal information.

==================================================
132. DEMO DATA
==================================================

Create realistic development/demo seed.

School:

Bright Future School System

Campuses:

Main Campus — Multan

Cantt Campus — Multan

Girls Campus — Multan

Academic Year:

2026–2027

Students examples:

Ali Ahmed

Sara Khan

Hamza Raza

Ayesha Malik

Create realistic:

Classes

Teachers

Fees

Attendance

Invoices

Payments

Books

Employees

Payroll

==================================================
133. DESIGN SYSTEM
==================================================

Create shared UI package.

Components:

Button

Input

Select

MultiSelect

Checkbox

Radio

Switch

DatePicker

TimePicker

FileUpload

Table

DataGrid

Card

StatCard

Chart

Tabs

Breadcrumb

Sidebar

Navbar

Badge

StatusBadge

Avatar

Tooltip

Dropdown

CommandPalette

Dialog

Drawer

Toast

Alert

Pagination

Stepper

Timeline

Calendar

EmptyState

Skeleton

Progress

==================================================
134. VISUAL STYLE
==================================================

Professional enterprise software.

Avoid:

Excessive gradient

Glassmorphism

Huge whitespace

Huge cards

Cartoon design

Over-rounded elements

Use:

Clear hierarchy

Compact layouts

Readable typography

Subtle border

Subtle shadow

Professional tables

Desktop-first workflows

==================================================
135. DASHBOARDS
==================================================

Build role-aware dashboards.

Principal Dashboard

Accounts Dashboard

Teacher Dashboard

HR Dashboard

Library Dashboard

Transport Dashboard

Inventory Dashboard

Platform Admin Dashboard

Users should see relevant information, not every metric.

==================================================
136. MAIN SCHOOL DASHBOARD
==================================================

Metrics:

Total Students

Active Students

Teachers

Staff

Present Today

Absent Today

Today's Collection

Outstanding Fees

New Admissions

Monthly Expenses

Charts:

Enrollment

Attendance

Revenue

Expenses

Admissions

Show:

Recent payments

Upcoming exams

Pending approvals

Absent students

Announcements

Calendar

Backup status

Sync status

==================================================
137. QUICK ACTIONS
==================================================

Quick create menu:

Student

Admission

Collect Fee

Employee

Attendance

Expense

Invoice

Announcement

Task

==================================================
138. PRINT TEMPLATES
==================================================

Templates must be school configurable.

Include school:

Logo

Name

Address

Phone

Signatures

Stamp placeholder

Footer

==================================================
139. NOTIFICATION TEMPLATE ENGINE
==================================================

Support variables.

Example:

Dear {{guardian.name}},

{{student.name}} was marked absent on {{date}}.

Outstanding fee:
{{student.outstanding_fee}}

==================================================
140. VERSIONING
==================================================

Track:

Application version

API version

Database schema version

Desktop version

Server version

Sync protocol version

Do not allow incompatible sync silently.

==================================================
141. MIGRATION SAFETY
==================================================

Database migrations must:

Be versioned

Be reviewed

Be backward-aware where possible

Avoid destructive migrations without explicit migration plan

Backup before risky production upgrade

==================================================
142. RELEASE MANAGEMENT
==================================================

Release workflow:

Development

Testing

Staging

Release Candidate

Stable

Maintain release notes.

==================================================
143. INITIAL MVP BOUNDARY
==================================================

Do NOT wait until all 60+ phases are complete before producing usable software.

First sellable MVP should include approximately:

Foundation

Tenant

Campus

Users

Permissions

Offline Desktop

Sync

Academic Years

Classes

Sections

Subjects

Admissions

Students

Attendance

Timetable

Exams

Results

Fees

Basic Accounting

Employees

Basic Payroll

Reports

Backup

Settings

After MVP stabilize and add operational modules.

==================================================
144. MVP EXIT CRITERIA
==================================================

MVP must successfully demonstrate:

1. Create School
2. Create Campus
3. Create Academic Year
4. Create Users
5. Configure Roles
6. Create Classes
7. Admit Student
8. Student appears in class
9. Take Attendance Offline
10. Synchronize Attendance
11. Generate Fee Invoice
12. Collect Fee
13. Generate Receipt
14. Accounting entry generated
15. Create Exam
16. Enter Marks
17. Publish Result
18. Print Result Card
19. Create Employee
20. Process Salary
21. Backup System
22. Restore test
23. Tenant isolation verified
24. RBAC verified
25. Cloud/Local connection works

==================================================
145. DO NOT MAKE THESE MISTAKES
==================================================

Do not:

Turn everything into microservices.

Put business logic in frontend.

Trust frontend tenant IDs.

Use integer-only distributed IDs.

Sync the whole DB repeatedly.

Delete financial transactions.

Ignore offline conflict handling.

Make one giant users table containing all student/employee logic.

Hardcode school-specific rules.

Hardcode Pakistan-only architecture.

Skip audit logs.

Skip permission tests.

Skip backup restoration.

Build dashboards without operational workflows.

Build UI before domain model.

Mix customer platform admin with school admin permissions.

==================================================
146. AGENT WORKING METHOD
==================================================

You must work like a senior engineering team.

For every phase output before implementation:

PHASE NAME

Goal

Business Requirements

Entities

Database Schema

Relationships

Permissions

API Endpoints

Desktop Screens

Offline Behavior

Sync Behavior

Validation Rules

Audit Requirements

Edge Cases

Testing Plan

Then implement the phase.

After implementation output:

Files Created

Files Modified

Migrations

Endpoints

Screens

Tests

Known Limitations

Next Phase

==================================================
147. PROGRESS TRACKING
==================================================

Maintain:

docs/PROJECT_STATUS.md

It must contain:

Completed phases

Current phase

Pending phases

Architecture decisions

Known issues

Technical debt

Blocked items

Tests status

Deployment status

Do not lose project state.

==================================================
148. TASK TRACKING
==================================================

Create implementation checklists.

Example:

[ ] DB migration

[ ] repository

[ ] domain service

[ ] API

[ ] permissions

[ ] audit

[ ] frontend

[ ] local SQLite

[ ] sync

[ ] tests

[ ] docs

Mark completed only when truly complete.

==================================================
149. DO NOT SKIP PREVIOUS WORK
==================================================

Before implementing a new phase:

Review current repository.

Reuse existing components.

Reuse existing domain patterns.

Do not recreate duplicate modules.

Do not break working features.

==================================================
150. FINAL TARGET
==================================================

The final system must become a complete commercial:

SCHOOL ERP
+
DESKTOP APPLICATION
+
CLOUD PLATFORM
+
ON-PREMISE PLATFORM
+
OFFLINE-FIRST APPLICATION
+
MULTI-CAMPUS SYSTEM
+
FINANCE SYSTEM
+
HR SYSTEM
+
ACADEMIC SYSTEM
+
OPERATIONS SYSTEM
+
PLATFORM MANAGEMENT SYSTEM

The architecture must be capable of supporting thousands of schools without rewriting the core product.

==================================================
151. STARTING INSTRUCTION
==================================================

Start with Phase 0 only.

Do not attempt to generate the whole application in one uncontrolled change.

First:

1. Analyze this complete specification.
2. Produce the proposed final architecture.
3. Produce repository structure.
4. Produce database foundation strategy.
5. Produce offline/sync architecture.
6. Produce deployment architecture.
7. Produce security architecture.
8. Produce implementation roadmap.
9. Create PROJECT_STATUS.md.
10. Create architecture documentation.
11. Implement Phase 0.
12. Test Phase 0.
13. Report exactly what has been completed.

After Phase 0 is complete, continue to Phase 1.

Continue phase-by-phase.

Never silently skip a phase.

If an implementation detail is unclear, choose the option that provides the best:

- maintainability
- offline reliability
- data integrity
- security
- tenant isolation
- extensibility
- commercial viability

Do not reduce requirements merely to finish faster.

Build this as a real production software product.