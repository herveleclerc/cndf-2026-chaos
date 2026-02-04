#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_scale_fail"

echo "-----------------------------------"
echo "Trafic s'effondre. Latence = 2s."
echo "-----------------------------------"

echo "\n"

echo "---------------------------------------------------------------"
echo "Mauvaise idée ! Vous saturez la base de données (Death Spiral)."
echo "---------------------------------------------------------------"
