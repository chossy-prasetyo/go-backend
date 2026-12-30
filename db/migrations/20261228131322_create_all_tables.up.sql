CREATE TABLE users (
    username VARCHAR(100) NOT NULL,
    password VARCHAR(100) NOT NULL,
    name     VARCHAR(100) NOT NULL,
    token    VARCHAR(100) NULL,
    PRIMARY KEY (username)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE contacts (
    id         INT          NOT NULL AUTO_INCREMENT,
    first_name VARCHAR(100) NOT NULL,
    last_name  VARCHAR(100) NULL,
    email      VARCHAR(200) NULL,
    phone      VARCHAR(20)  NULL,
    username   VARCHAR(100) NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT contacts_username_fkey
        FOREIGN KEY (username) REFERENCES users (username)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE addresses (
    id          INT          NOT NULL AUTO_INCREMENT,
    street      VARCHAR(255) NULL,
    city        VARCHAR(100) NOT NULL,
    province    VARCHAR(100) NOT NULL,
    country     VARCHAR(100) NOT NULL,
    postal_code VARCHAR(10)  NULL,
    contact_id  INT          NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT addresses_contact_id_fkey
        FOREIGN KEY (contact_id) REFERENCES contacts (id)
        ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;