export type TaskStatus = 'todo' | 'in_progress' | 'done';
export type TaskPriority = 'low' | 'medium' | 'high';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface Task {
    id: number;
    user_id: number;
    title: string;
    description: string | null;
    status: TaskStatus;
    priority: TaskPriority;
    due_date: string | null;
    created_at: string;
    updated_at: string;
}

export interface TaskStats {
    total: number;
    todo: number;
    in_progress: number;
    done: number;
    high_priority: number;
}

export interface TaskFilters {
    search: string;
    status: string;
    priority: string;
}

export type SharedProps = {
    name: string;
    status: unknown;
    auth: {
        user: User | null;
    };
    [key: string]: unknown;
};
