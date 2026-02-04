#!/bin/bash
kubectl label node aks-main-25894572-vmss000000   role=admin
kubectl label nodes aks-main-25894572-vmss000001  role=shop
kubectl label nodes aks-main-25894572-vmss000002  role=shop
