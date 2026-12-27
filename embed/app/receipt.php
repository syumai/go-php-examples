<?php
$total = 0;
foreach (array_slice($argv, 1) as $id) {
    $price = go_price($id);
    printf("%s  %d JPY\n", $id, $price);
    $total += $price;
}
printf("Total  %d JPY\n", $total);
