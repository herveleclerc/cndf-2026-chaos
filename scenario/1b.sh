#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_cpu_risk"

echo "-----------------------------------"
echo "Pods clignotent rouge/vert."
echo "-----------------------------------"

echo "\n"
echo "----------------------------------------------------"
echo "Risqué ! Les pods redémarrent en boucle (Kill Loop)."
echo "----------------------------------------------------"
