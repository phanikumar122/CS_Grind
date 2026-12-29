export type Role = "USER" | "ADMIN";

export interface User {
  email_verified: boolean;
  id: string;
  email: string;
  display_name: string;
  role: Role;
  created_at: string;
}

export type Phase = "BEFORE_START" | "ACTIVE" | "AFTER_END";

export interface Program {
  year: number;
  start_date: string;
  end_date: string;
  phase: Phase;
  day_number: number | null;
  display_day_number: number;
  days_until_start: number;
  total_days: number;
  year_progress_pct: number;
  can_complete: boolean;
}

export interface Quote {
  text: string;
  author: string | null;
}

export interface LandingData {
  today_ist: string;
  program: Program;
  quote: Quote | null;
}

export interface ScheduleSubject {
  id: string;
  code: string;
  name: string;
}

export interface ScheduleTopic {
  id: string;
  title: string;
  slug: string;
  description: string;
  difficulty: string;
}

export interface ScheduleSubtopic {
  id: string;
  title: string;
  slug: string;
  description: string;
}

export interface Schedule {
  subject: ScheduleSubject;
  topic: ScheduleTopic;
  subtopic: ScheduleSubtopic;
  difficulty: string;
  estimated_minutes: number | null;
  learning_objectives: string[];
}

export interface Resource {
  provider?: string;
  kind?: string;
  author?: string;
  note?: string;
  checked_at?: string | null;
  id: string;
  title: string;
  url: string;
  description: string;
  category: string | null;
}

export type TrackCode = "DSA" | "CORE_CS";

export interface TrackDay {
  focus_resource_ids?: string[];
  track: TrackCode;
  schedule: Schedule | null;
  resources: Resource[];
}

export interface Completion {
  dsa_completed: boolean;
  core_completed: boolean;
  day_completed: boolean;
  dsa_completed_at: string | null;
  core_completed_at: string | null;
  completed_at: string | null;
}

export interface Streak {
  current: number;
  longest: number;
  total_completed_days: number;
  last_completed_date: string | null;
}

export interface ProgressSummary {
  overall_pct: number;
  dsa_pct: number;
  core_cs_pct: number;
  completed_days: number;
  dsa_completed_days: number;
  core_cs_completed_days: number;
  total_days: number;
}

export interface TodayView {
  today_ist: string;
  program: Program;
  tracks: TrackDay[];
  completion: Completion;
  streak: Streak;
  progress: ProgressSummary;
}

export interface CalendarDay {
  date: string;
  day_number: number;
  dsa_completed: boolean;
  core_completed: boolean;
  day_completed: boolean;
  is_today: boolean;
  is_future: boolean;
}

export interface ProgressView {
  today_ist: string;
  program: Program;
  streak: Streak;
  progress: ProgressSummary;
  calendar: CalendarDay[];
}

export interface WhiteboardSummary {
  id: string;
  title: string;
  subject_id: string | null;
  topic_id: string | null;
  subtopic_id: string | null;
  subject_name: string | null;
  topic_title: string | null;
  subtopic_title: string | null;
  scene_version: number;
  created_at: string;
  updated_at: string;
}

export interface StoredScene {
  type?: string;
  version?: number;
  elements?: unknown[];
  appState?: Record<string, unknown>;
  files?: Record<string, unknown>;
}

export interface Whiteboard extends WhiteboardSummary {
  scene: StoredScene;
}

export interface SubtopicOption {
  id: string;
  title: string;
  slug: string;
}

export interface TopicOption {
  id: string;
  title: string;
  slug: string;
  subtopics: SubtopicOption[];
}

export interface SubjectOption {
  id: string;
  track: TrackCode;
  code: string;
  name: string;
  slug: string;
  topics: TopicOption[];
}

export interface WhiteboardOptions {
  subjects: SubjectOption[];
}

export interface ReminderPreference {
  enabled: boolean;
  updated_at: string | null;
}

export interface RoadmapEntry {
  resource_ids: string[];
  focus_resource_ids: string[];
  subject_code: string;
  subject_name: string;
  topic_title: string;
  subtopic_title: string;
  difficulty: string;
  estimated_minutes: number | null;
}

export interface RoadmapDay {
  day_number: number;
  date: string;
  dsa: RoadmapEntry | null;
  core: RoadmapEntry | null;
}

export interface RoadmapData {
  resources: Resource[];
  today_ist: string;
  program: Program;
  days: RoadmapDay[];
}
