#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_reboot_fail"

echo "--------------------------------------------------"
echo "Un pod rouge (Error) apparaît. Site toujours down."
echo "--------------------------------------------------"

echo "\n"
echo "-------------------------------------------------------"
echo "Panique inutile. Le nœud est physiquement mort."
echo "-------------------------------------------------------"  
