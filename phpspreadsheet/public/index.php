<?php
use PhpOffice\PhpSpreadsheet\Spreadsheet;
use PhpOffice\PhpSpreadsheet\Writer\Xlsx;

require dirname(__DIR__) . '/vendor/autoload.php';
$book = new Spreadsheet();
$sheet = $book->getActiveSheet();
$sheet->setTitle('Route budget');
$sheet->fromArray([
    ['Item', 'Quantity', 'Unit price', 'Amount'],
    ['Bike hire', 2, 1500, '=B2*C2'],
    ['Lunch', 2, 900, '=B3*C3'],
    ['Total', null, null, '=SUM(D2:D3)'],
]);
$sheet->getStyle('A1:D1')->getFont()->setBold(true);
$sheet->getColumnDimension('A')->setWidth(20);
header('Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet');
header('Content-Disposition: attachment; filename="budget.xlsx"');
(new Xlsx($book))->save('php://output');
