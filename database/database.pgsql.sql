--
--
drop table if exists transactions;
drop type if exists transaction_type;
--
-- Transaction Type
create type transaction_type as enum ('bet', 'win');
--
-- Transaction table (TimescaleDB variant)
create table if not exists transactions (
	id varchar(28) not null,
	user_id bigint not null,
	type transaction_type not null,
	amount bigint not null,
	time timestamptz(3) not null
);
--
-- Indices
create index transactions_id_idx on transactions(id);
create index transactions_user_id_idx on transactions(user_id);
create index transactions_type_idx on transactions(type);
