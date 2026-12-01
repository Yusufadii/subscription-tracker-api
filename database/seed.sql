--
-- PostgreSQL database cluster dump
--

-- Started on 2026-12-01 16:00:17

\restrict nGuHG434Ts1qPh8tid12JSTsi5s6BUjWetmycxoVDKV6SOyyGCZeXg2uvLbT0dy

SET default_transaction_read_only = off;

SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;

--
-- Roles
--

CREATE ROLE admin;
ALTER ROLE admin WITH SUPERUSER INHERIT CREATEROLE CREATEDB LOGIN REPLICATION BYPASSRLS PASSWORD 'SCRAM-SHA-256$4096:SMff3zECAFmowteRnAjZSg==$OQ79uK8KEMAS0SpwuISGiYBkIZ7BSAsp7iSs+zGK9DY=:YGky1R/doQouH5eMhfljF7OjFQQpklb+cu9VhkELcB4=';

--
-- User Configurations
--








\unrestrict nGuHG434Ts1qPh8tid12JSTsi5s6BUjWetmycxoVDKV6SOyyGCZeXg2uvLbT0dy

--
-- Databases
--

--
-- Database "template1" dump
--

\connect template1

--
-- PostgreSQL database dump
--

\restrict DzJgfd46Y5iHYNevoDrcjeSnf0WdSOZpfLWvsFoRiXlGdmfcsMUic9HxKRPu0lS

-- Dumped from database version 16.16
-- Dumped by pg_dump version 18.4

-- Started on 2026-12-01 16:00:17

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

-- Completed on 2026-12-01 16:00:17

--
-- PostgreSQL database dump complete
--

\unrestrict DzJgfd46Y5iHYNevoDrcjeSnf0WdSOZpfLWvsFoRiXlGdmfcsMUic9HxKRPu0lS

--
-- Database "postgres" dump
--

\connect postgres

--
-- PostgreSQL database dump
--

\restrict Hgck9k3DbPNXf3TmrEtbbobSNcv9M81KlwXJKbog189cGnYpYx0v8gWFZtb3QBg

-- Dumped from database version 16.16
-- Dumped by pg_dump version 18.4

-- Started on 2026-12-01 16:00:17

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

-- Completed on 2026-12-01 16:00:17

--
-- PostgreSQL database dump complete
--

\unrestrict Hgck9k3DbPNXf3TmrEtbbobSNcv9M81KlwXJKbog189cGnYpYx0v8gWFZtb3QBg

--
-- Database "subscription_tracker" dump
--

--
-- PostgreSQL database dump
--

\restrict rOIse7JbHaCaWspmIV2cYQcrmS2LWLwyTeXzQGnOcUdABW2pRgN7JBVdvFb7426

-- Dumped from database version 16.16
-- Dumped by pg_dump version 18.4

-- Started on 2026-12-01 16:00:17

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- TOC entry 3495 (class 1262 OID 16392)
-- Name: subscription_tracker; Type: DATABASE; Schema: -; Owner: admin
--

CREATE DATABASE subscription_tracker WITH TEMPLATE = template0 ENCODING = 'UTF8' LOCALE_PROVIDER = libc LOCALE = 'en_US.utf8';


ALTER DATABASE subscription_tracker OWNER TO admin;

\unrestrict rOIse7JbHaCaWspmIV2cYQcrmS2LWLwyTeXzQGnOcUdABW2pRgN7JBVdvFb7426
\connect subscription_tracker
\restrict rOIse7JbHaCaWspmIV2cYQcrmS2LWLwyTeXzQGnOcUdABW2pRgN7JBVdvFb7426

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- TOC entry 222 (class 1259 OID 16438)
-- Name: blacklisted_tokens; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.blacklisted_tokens (
    id integer NOT NULL,
    token text NOT NULL,
    expired_at timestamp with time zone NOT NULL
);
ALTER TABLE ONLY public.blacklisted_tokens ALTER COLUMN id SET (pg_attver=40273128);
ALTER TABLE ONLY public.blacklisted_tokens ALTER COLUMN token SET (pg_attver=40273128);
ALTER TABLE ONLY public.blacklisted_tokens ALTER COLUMN expired_at SET (pg_attver=40273128);


ALTER TABLE public.blacklisted_tokens OWNER TO admin;

--
-- TOC entry 221 (class 1259 OID 16437)
-- Name: blacklisted_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

CREATE SEQUENCE public.blacklisted_tokens_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.blacklisted_tokens_id_seq OWNER TO admin;

--
-- TOC entry 3496 (class 0 OID 0)
-- Dependencies: 221
-- Name: blacklisted_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin
--

ALTER SEQUENCE public.blacklisted_tokens_id_seq OWNED BY public.blacklisted_tokens.id;


--
-- TOC entry 218 (class 1259 OID 16406)
-- Name: categories; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.categories (
    id integer NOT NULL,
    user_id integer,
    name character varying(50) NOT NULL
);
ALTER TABLE ONLY public.categories ALTER COLUMN id SET (pg_attver=40223384);
ALTER TABLE ONLY public.categories ALTER COLUMN user_id SET (pg_attver=40223384);
ALTER TABLE ONLY public.categories ALTER COLUMN name SET (pg_attver=40223384);


ALTER TABLE public.categories OWNER TO admin;

--
-- TOC entry 217 (class 1259 OID 16405)
-- Name: categories_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

CREATE SEQUENCE public.categories_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.categories_id_seq OWNER TO admin;

--
-- TOC entry 3497 (class 0 OID 0)
-- Dependencies: 217
-- Name: categories_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin
--

ALTER SEQUENCE public.categories_id_seq OWNED BY public.categories.id;


--
-- TOC entry 220 (class 1259 OID 16418)
-- Name: transactions; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.transactions (
    id integer NOT NULL,
    user_id integer NOT NULL,
    category_id integer,
    title character varying(150) NOT NULL,
    amount numeric(12,2) NOT NULL,
    type character varying(20) NOT NULL,
    transaction_date date DEFAULT CURRENT_DATE NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    user_name character varying(100),
    CONSTRAINT transactions_type_check CHECK (((type)::text = ANY ((ARRAY['expense'::character varying, 'income'::character varying])::text[])))
);
ALTER TABLE ONLY public.transactions ALTER COLUMN id SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN user_id SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN category_id SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN title SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN amount SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN type SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN transaction_date SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN created_at SET (pg_attver=40245936);
ALTER TABLE ONLY public.transactions ALTER COLUMN user_name SET (pg_attver=40299952);


ALTER TABLE public.transactions OWNER TO admin;

--
-- TOC entry 219 (class 1259 OID 16417)
-- Name: transactions_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

CREATE SEQUENCE public.transactions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.transactions_id_seq OWNER TO admin;

--
-- TOC entry 3498 (class 0 OID 0)
-- Dependencies: 219
-- Name: transactions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin
--

ALTER SEQUENCE public.transactions_id_seq OWNED BY public.transactions.id;


--
-- TOC entry 216 (class 1259 OID 16394)
-- Name: users; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.users (
    id integer NOT NULL,
    name character varying(100) NOT NULL,
    email character varying(150) NOT NULL,
    password_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);
ALTER TABLE ONLY public.users ALTER COLUMN id SET (pg_attver=40198704);
ALTER TABLE ONLY public.users ALTER COLUMN name SET (pg_attver=40198704);
ALTER TABLE ONLY public.users ALTER COLUMN email SET (pg_attver=40198704);
ALTER TABLE ONLY public.users ALTER COLUMN password_hash SET (pg_attver=40198704);
ALTER TABLE ONLY public.users ALTER COLUMN created_at SET (pg_attver=40198704);


ALTER TABLE public.users OWNER TO admin;

--
-- TOC entry 215 (class 1259 OID 16393)
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

CREATE SEQUENCE public.users_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.users_id_seq OWNER TO admin;

--
-- TOC entry 3499 (class 0 OID 0)
-- Dependencies: 215
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- TOC entry 3322 (class 2604 OID 16441)
-- Name: blacklisted_tokens id; Type: DEFAULT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.blacklisted_tokens ALTER COLUMN id SET DEFAULT nextval('public.blacklisted_tokens_id_seq'::regclass);


--
-- TOC entry 3318 (class 2604 OID 16409)
-- Name: categories id; Type: DEFAULT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.categories ALTER COLUMN id SET DEFAULT nextval('public.categories_id_seq'::regclass);


--
-- TOC entry 3319 (class 2604 OID 16421)
-- Name: transactions id; Type: DEFAULT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.transactions ALTER COLUMN id SET DEFAULT nextval('public.transactions_id_seq'::regclass);


--
-- TOC entry 3316 (class 2604 OID 16397)
-- Name: users id; Type: DEFAULT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- TOC entry 3489 (class 0 OID 16438)
-- Dependencies: 222
-- Data for Name: blacklisted_tokens; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.blacklisted_tokens (id, token, expired_at) FROM stdin;
1	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJlbWFpbCI6ImFkaUBleGFtcGxlLmNvbSIsImV4cCI6MTc5NTAwNTk1NCwidXNlcl9pZCI6MX0.rEyULjE_9G0AeKPMzl0kpZBqb3lPue9EytfnX9yMv_A	2026-11-18 12:45:54+00
\.


--
-- TOC entry 3485 (class 0 OID 16406)
-- Dependencies: 218
-- Data for Name: categories; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.categories (id, user_id, name) FROM stdin;
2	1	Streaming & Hiburan
\.


--
-- TOC entry 3487 (class 0 OID 16418)
-- Dependencies: 220
-- Data for Name: transactions; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.transactions (id, user_id, category_id, title, amount, type, transaction_date, created_at, user_name) FROM stdin;
2	1	2	Netflix Premium	186000.00	expense	2026-11-19	2026-11-20 03:05:00.089012+00	\N
3	1	2	Youtube Premium	99000.00	expense	2026-11-19	2026-11-20 03:57:43.395471+00	\N
\.


--
-- TOC entry 3483 (class 0 OID 16394)
-- Dependencies: 216
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: admin
--

COPY public.users (id, name, email, password_hash, created_at) FROM stdin;
1	Adi	adi@example.com	$2a$10$n3apxhddX5Qf9lxqeuWm0uO/AeY077ErKffZ6j5DQagRn1NyKUV1O	2026-11-17 09:37:37.477649+00
\.


--
-- TOC entry 3500 (class 0 OID 0)
-- Dependencies: 221
-- Name: blacklisted_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.blacklisted_tokens_id_seq', 1, true);


--
-- TOC entry 3501 (class 0 OID 0)
-- Dependencies: 217
-- Name: categories_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.categories_id_seq', 2, true);


--
-- TOC entry 3502 (class 0 OID 0)
-- Dependencies: 219
-- Name: transactions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.transactions_id_seq', 3, true);


--
-- TOC entry 3503 (class 0 OID 0)
-- Dependencies: 215
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: admin
--

SELECT pg_catalog.setval('public.users_id_seq', 1, true);


--
-- TOC entry 3334 (class 2606 OID 16445)
-- Name: blacklisted_tokens blacklisted_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.blacklisted_tokens
    ADD CONSTRAINT blacklisted_tokens_pkey PRIMARY KEY (id);


--
-- TOC entry 3329 (class 2606 OID 16411)
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- TOC entry 3332 (class 2606 OID 16426)
-- Name: transactions transactions_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);


--
-- TOC entry 3325 (class 2606 OID 16404)
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- TOC entry 3327 (class 2606 OID 16402)
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- TOC entry 3335 (class 1259 OID 16446)
-- Name: idx_blacklisted_tokens_token; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_blacklisted_tokens_token ON public.blacklisted_tokens USING btree (token);


--
-- TOC entry 3330 (class 1259 OID 16447)
-- Name: idx_transactions_user_id; Type: INDEX; Schema: public; Owner: admin
--

CREATE INDEX idx_transactions_user_id ON public.transactions USING btree (user_id);


--
-- TOC entry 3336 (class 2606 OID 16412)
-- Name: categories categories_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- TOC entry 3337 (class 2606 OID 16432)
-- Name: transactions transactions_category_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.categories(id) ON DELETE SET NULL;


--
-- TOC entry 3338 (class 2606 OID 16427)
-- Name: transactions transactions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


-- Completed on 2026-12-01 16:00:18

--
-- PostgreSQL database dump complete
--

\unrestrict rOIse7JbHaCaWspmIV2cYQcrmS2LWLwyTeXzQGnOcUdABW2pRgN7JBVdvFb7426

-- Completed on 2026-12-01 16:00:18

--
-- PostgreSQL database cluster dump complete
--

