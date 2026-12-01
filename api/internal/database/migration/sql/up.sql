DROP SCHEMA public CASCADE;

CREATE SCHEMA public;

-- CREATE TABLE public.users (
--     id SERIAL PRIMARY KEY,
--     name VARCHAR(255) NOT NULL,
--     cpf VARCHAR(11) NOT NULL,
--     login VARCHAR(255) NOT NULL UNIQUE,
--     password VARCHAR(255) NOT NULL,
--     created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
--     updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
-- );

CREATE TABLE public.categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE public.products (
    id SERIAL PRIMARY KEY,
    product_image_type VARCHAR(20) NULL CHECK (product_image_type IN ('jpeg', 'png')) DEFAULT NULL,
    product_image BYTEA NULL,
    category_id INTEGER NOT NULL REFERENCES public.categories(id),
    name VARCHAR(255) NOT NULL,
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    amount NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_products_category_id
    ON public.products (category_id);

CREATE TABLE public.attribute_definitions (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NULL REFERENCES public.products(id),
    category_id INTEGER NULL REFERENCES public.categories(id),
    name VARCHAR(255) NOT NULL,
    key VARCHAR(100) NOT NULL,
    data_type VARCHAR(20) NOT NULL CHECK (data_type IN ('text', 'number', 'boolean', 'select')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL, 
    CHECK (
        (category_id IS NOT NULL) <> (product_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX uq_attribute_definitions_global_key
    ON public.attribute_definitions (key)
    WHERE product_id IS NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX uq_attribute_definitions_product_key
    ON public.attribute_definitions (product_id, key)
    WHERE product_id IS NOT NULL AND deleted_at IS NULL;

-- CREATE TABLE public.category_attributes (
--     id SERIAL PRIMARY KEY,
--     category_id INTEGER NOT NULL REFERENCES public.categories(id),
--     attribute_definition_id INTEGER NOT NULL
--         REFERENCES public.attribute_definitions(id),
--     is_required BOOLEAN NOT NULL DEFAULT FALSE,
--     created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
--     updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
--     deleted_at TIMESTAMPTZ NULL, 

--     UNIQUE (category_id, attribute_definition_id)
-- );

CREATE TABLE public.product_attribute_values (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES public.products(id),
    attribute_definition_id INTEGER NOT NULL
        REFERENCES public.attribute_definitions(id),
    value JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL, 

    UNIQUE (product_id, attribute_definition_id)
);

CREATE INDEX idx_product_attribute_values_definition_id
    ON public.product_attribute_values (attribute_definition_id);

CREATE TABLE public.shopping_cart (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NULL REFERENCES public.products(id) DEFAULT 1,
    freight NUMERIC(12, 2) NOT NULL,
    discount NUMERIC(12, 2) NOT NULL,
    sub_total NUMERIC(12, 2) NOT NULL,
    total NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),   
    deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE shopping_cart
ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'pending'
CONSTRAINT shopping_cart_status_items_check
CHECK (status IN ('pending', 'paid'));
    
CREATE TABLE public.shopping_cart_items (
    id SERIAL PRIMARY KEY,
    shopping_cart_id INTEGER NOT NULL REFERENCES public.shopping_cart(id),
    product_id INTEGER NOT NULL REFERENCES public.products(id),
    price NUMERIC(12, 2) NOT NULL DEFAULT 0,
    amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    discount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    freight NUMERIC(12, 2) NOT NULL DEFAULT 0,
    sub_total NUMERIC(12, 2) NOT NULL,
    total NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),   
    deleted_at TIMESTAMPTZ NULL
);
ALTER TABLE shopping_cart_items
ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'pending'
CONSTRAINT shopping_cart_status_items_check
CHECK (status IN ('pending', 'paid'));
    
CREATE TABLE public.payment_forms (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()   
);

INSERT INTO public.payment_forms (name)
VALUES ('Dinheiro'), ('PIX'), ('Cartão');

CREATE TABLE public.orders (
    id SERIAL PRIMARY KEY,
    shopping_cart_id INTEGER NOT NULL REFERENCES public.shopping_cart(id),
    discount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    freight NUMERIC(12, 2) NOT NULL DEFAULT 0,
    sub_total NUMERIC(12, 2) NOT NULL,
    total NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE public.payment_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES public.orders(id),
    payment_form_id INTEGER NOT NULL REFERENCES public.payment_forms(id),
    amount_paid NUMERIC(12, 2) NOT NULL CHECK (amount_paid >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
