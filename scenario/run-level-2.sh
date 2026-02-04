#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
sleep 5
curl "https://my.chaos.leclerc.biz/api/admin/level?set=2"
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_init"