#!/bin/sh
if [ ! -f /app/forum.db ]; then
    touch /app/forum.db
fi
exec ./main