#!/bin/bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
sleep 5
curl "https://my.chaos.leclerc.biz/api/admin/level?set=3"
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_init"