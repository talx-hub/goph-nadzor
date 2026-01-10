CREATE STREAM messages_stream (
    user_id      STRING,
    recipient_id STRING,
    message      STRING,
    timestamp    BIGINT
) WITH (
    KAFKA_TOPIC='messages',
    VALUE_FORMAT='JSON'
);

CREATE TABLE total_messages AS
SELECT
    'all' AS key,
    COUNT(*) AS total_messages
FROM messages_stream
GROUP BY 'all'
EMIT CHANGES;

CREATE TABLE user_statistics_2 AS
SELECT
    user_id,
    COUNT(*) AS messages_sent,
    COUNT(recipient_id) AS unique_recipients
FROM messages_stream
GROUP BY user_id, recipient_id
EMIT CHANGES;



SELECT * FROM total_messages;
SELECT * FROM unique_recipients;
