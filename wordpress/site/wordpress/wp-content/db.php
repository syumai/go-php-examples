<?php
// WordPress database drop-in. Keep wpdb's preparation, caching and CRUD
// methods. Go owns one MySQL connection for the duration of the request.
final class GoWPDB extends wpdb {
    private string $version;

    public function db_connect($allow_bail = true) {
        $this->is_mysql = true;
        $this->ready = true;
        $this->version = $this->get_var('SELECT VERSION()');
        $this->init_charset();
        return true;
    }

    public function db_server_info() {
        return $this->version;
    }

    public function check_connection($allow_bail = true) {
        return $this->ready && false !== $this->query('SELECT 1');
    }

    public function close() {
        $this->ready = false;
        return true;
    }

    public function _real_escape($data) {
        if (!is_scalar($data)) {
            return '';
        }
        // The Go connection uses utf8mb4 and MySQL backslash escapes.
        return $this->add_placeholder_escape(strtr((string) $data, [
            "\\" => "\\\\", "\0" => "\\0", "\n" => "\\n", "\r" => "\\r",
            "'" => "\\'", '"' => '\\"', "\x1a" => "\\Z",
        ]));
    }

    public function query($query) {
        if (!$this->ready || !($query = apply_filters('query', $query))) {
            return false;
        }
        $this->flush();
        $this->check_current_query = true;
        $this->last_query = $query;
        ++$this->num_queries;
        $reply = wp_go_query(base64_encode($query));
        if (isset($reply->error)) {
            $this->last_error = $reply->error;
            $this->insert_id = 0;
            $this->print_error($this->last_error);
            return false;
        }
        if (isset($reply->columns)) {
            $this->col_info = array_map(static fn($name) => (object) ['name' => $name], $reply->columns);
            foreach ($reply->rows as $values) {
                $this->last_result[] = (object) array_combine($reply->columns, array_map(
                    static fn($v) => $v === null ? null : base64_decode($v), $values
                ));
            }
            return $this->num_rows = count($this->last_result);
        }
        if (preg_match('/^\s*(insert|replace)\b/i', $query)) {
            $this->insert_id = $reply->id;
        }
        $this->rows_affected = $reply->affected;
        return preg_match('/^\s*(create|alter|truncate|drop)\b/i', $query) ? true : $this->rows_affected;
    }
}

$wpdb = new GoWPDB(DB_USER, DB_PASSWORD, DB_NAME, DB_HOST);
