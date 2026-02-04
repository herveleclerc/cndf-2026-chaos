#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_flush_fail"

echo "-------------------------------------------"
echo "Erreur 500 permanente. Trafic à 0."
echo "-------------------------------------------"

echo "\n"
echo "-------------------------------------------------------"
echo "Catastrophe ! Vous avez coupé tout le réseau."
echo "-------------------------------------------------------"
