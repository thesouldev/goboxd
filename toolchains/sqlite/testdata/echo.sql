CREATE TABLE people (name);
.import /dev/stdin people
SELECT 'hello ' || name FROM people;
