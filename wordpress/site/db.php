<?php
class JournalDB extends wpdb {
    const LIST_SQL = "SELECT id, post_title, post_excerpt, '' FROM wp_posts WHERE post_status='publish' AND post_type='post' ORDER BY id DESC LIMIT 50";
    const FIND_SQL = "SELECT id, post_title, post_excerpt, post_content FROM wp_posts WHERE post_status='publish' AND post_type='post' AND id=\$1";
    const INSERT_SQL = "INSERT INTO wp_posts (id,post_title,post_excerpt,post_content,post_status,post_type) SELECT COALESCE(MAX(id),0)+1,\$1,\$2,\$3,'publish','post' FROM wp_posts RETURNING id";

    function __construct(){ $this->ready=true; $this->charset='utf8mb4'; }
    function _real_escape($data){ return addslashes($data); }
    function db_version(){ return '8.0'; }
    function db_server_info(){ return '8.0'; }
    function get_col_charset($table,$column){ return 'utf8mb4'; }

    function query($query) {
        $this->flush();
        $this->last_query = $query;
        $id = 0;
        if (preg_match('/^SELECT \* FROM wp_posts WHERE ID = ([0-9]+) LIMIT 1$/iD', $query, $m)) {
            $id = (int)$m[1];
            $query = self::FIND_SQL;
        } elseif ($query !== self::LIST_SQL) {
            // Options, terms, metadata and users are outside the demo schema.
            return 0;
        }
        $this->last_result = wp_go_query(['sql'=>$query, 'id'=>$id]);
        foreach ($this->last_result as $row) {
            $row->post_type = 'post';
            $row->post_status = 'publish';
            $row->post_author = 1;
            $row->post_name = 'post-'.$row->ID;
            $row->post_date = $row->post_date_gmt = '2026-01-01 00:00:00';
        }
        return $this->num_rows = count($this->last_result);
    }

    function insert($table, $data, $format=null) {
        if ($table !== $this->posts || $data['post_type'] !== 'post' || $data['post_status'] !== 'publish') return false;
        $this->insert_id = (int)wp_go_query([
            'sql'=>self::INSERT_SQL, 'title'=>$data['post_title'],
            'excerpt'=>$data['post_excerpt'], 'content'=>$data['post_content'],
        ]);
        return $this->rows_affected = 1;
    }
}
$wpdb = new JournalDB();
