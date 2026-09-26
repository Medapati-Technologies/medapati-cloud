CREATE TABLE IF NOT EXISTS public.incidents (
    id VARCHAR(50) PRIMARY KEY,
    severity VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'OPEN',
    source VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE public.incidents IS 'Stores incident records and their current lifecycle state for the integrated event flow.';
CREATE INDEX IF NOT EXISTS idx_incidents_status_updated_at ON public.incidents (status, updated_at DESC);
