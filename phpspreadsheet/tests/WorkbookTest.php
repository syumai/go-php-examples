<?php
use PhpOffice\PhpSpreadsheet\IOFactory;

ob_start();
require dirname(__DIR__) . '/public/index.php';
$bytes = ob_get_clean();

$file = tempnam(sys_get_temp_dir(), 'book');
try {
    file_put_contents($file, $bytes);
    $reader = IOFactory::createReader('Xlsx');
    $sheet = $reader->load($file)->getActiveSheet();
    if ($sheet->getTitle() !== 'Route budget'
        || $sheet->getCell('D4')->getValue() !== '=SUM(D2:D3)'
        || (int) $sheet->getCell('D4')->getCalculatedValue() !== 4800) {
        throw new RuntimeException('Incorrect workbook contents');
    }
} finally {
    unlink($file);
}
