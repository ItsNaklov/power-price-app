CREATE TABLE electricity_prices (
id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, 
price_area VARCHAR(8) NOT NULL,
time_utc TIMESTAMPTZ NOT NULL,
price_eur_mwh NUMERIC(14, 4) NOT NULL,
price_dkk_mwh NUMERIC(14, 4) NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),


CONSTRAINT electricity_prices_area_time_uniqe
    UNIQUE (price_area, time_utc)

);
