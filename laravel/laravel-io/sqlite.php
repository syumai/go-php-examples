<?php
// Seed the schema that precedes the app's first remaining migration.
// Laravel.io keeps its earlier tables in a MySQL schema dump.
use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration {
    public function up(): void
    {
        $sql = file_get_contents(database_path('schema/mysql-schema.sql'));
        preg_match_all('/CREATE TABLE `(\w+)` \(\n(.*?)\n\) ENGINE=/s', $sql, $tables, PREG_SET_ORDER);
        if (count($tables) !== 18) {
            throw new RuntimeException('Unexpected Laravel.io schema');
        }
        foreach ($tables as [, $name, $body]) {
            if ($name === 'migrations') {
                continue;
            }
            $columns = $indexes = [];
            $auto = false;
            foreach (explode(",\n", $body) as $line) {
                $line = trim($line);
                if (preg_match('/^(UNIQUE )?KEY (`\w+`) (.+)$/', $line, $m)) {
                    $indexes[] = "CREATE {$m[1]}INDEX {$m[2]} ON `$name` {$m[3]}";
                    continue;
                }
                if (str_contains($line, 'AUTO_INCREMENT')) {
                    $line = '`id` INTEGER PRIMARY KEY AUTOINCREMENT';
                    $auto = true;
                } elseif ($auto && $line === 'PRIMARY KEY (`id`)') {
                    continue;
                }
                $columns[] = preg_replace([
                    '/ CHARACTER SET \w+/', '/ COLLATE \w+/', "/ COMMENT '[^']*'/", '/ unsigned/',
                ], '', $line);
            }
            DB::statement("CREATE TABLE `$name` (".implode(', ', $columns).')');
            foreach ($indexes as $index) {
                DB::statement($index);
            }
        }
    }
};
