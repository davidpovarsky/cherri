"""New reviewed 2022/204 transport for the unchanged public RuntimePoC workflow."""
from pathlib import Path
import ast
import base64
import datetime
import hashlib
import importlib.util
import json
import os
import platform
import re
import stat
import sys
import time
from urllib.parse import quote

P = Path(__file__).resolve().parent
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
HTTP_OWNER_SHA256 = '3d96e45dcd68d60c8da250938e0f2360bc1962322ed4bbd26c3fc03053afcb4d'
FINAL_IMPLEMENTATION = '69af0c7809511e6ef052ecbae7ce653fc21c22e9'
FINAL_TREE = '3b85b439f769719f502aad66339d4f5584339829'
FINAL_REF = 'agent/cherri-p10r15-final-k-53b8e1a-d4fceaa-20261202'
FINAL_PARENTS = ['e8e69a4b2c4b959c3400a6453d6db36cdc968f15']
FINAL_FILE_COUNT = 8607
SOURCE = FINAL_IMPLEMENTATION
SOURCE_TREE = FINAL_TREE
SOURCE_BRANCH = FINAL_REF
SOURCE_PARENTS = FINAL_PARENTS
SOURCE_FILE_COUNT = FINAL_FILE_COUNT
REPOSITORY = "davidpovarsky/cherri"
API_PREFIX = "/repos/" + REPOSITORY
API_VERSION = "2022-11-28"
ROOT_HANDOFF_SCHEMA = 'cherri-runtime-poc-root-reviewed-handoff/1'
ROOT_HANDOFF_BYTES = 767
ROOT_HANDOFF_SHA256 = '627078a500c96bb5759e617997e32c6253ca24f8ca41efee4f521a24255d1bc6'
ROOT_HANDOFF_BASE64 = 'ewogICJhbGxvd2VkQ2FzZXMiOiBbCiAgICAiaW9zMjctcnVudGltZS1wb2MiCiAgXSwKICAiZnVsbFNjcmlwdEFuZFBsYW5SZXZpZXdlZCI6IHRydWUsCiAgIm5hdGl2ZVJlcnVuc09yQ2FuY2VsbGF0aW9uIjogZmFsc2UsCiAgInBsYW5TaGEyNTYiOiAiODQ2Mjk3YmZjN2ViMDIzMWEzYTA3ZjhmMzI2YTIwY2NmMDVmOTlkMmE3YmZlYjc1ZmMzNjlkYzU0NzQ4N2M0MyIsCiAgInJlY29yZGVkVVRDIjogIjIwMjYtMTItMDJUMTQ6Mjk6NTYuMjMwOTk2KzAwOjAwIiwKICAicmVmIjogImFnZW50L2NoZXJyaS1wMTByMTUtZmluYWwtay01M2I4ZTFhLWQ0ZmNlYWEtMjAyNjEyMDIiLAogICJyZW1vdGVSZWZWZXJpZmllZCI6IHRydWUsCiAgInJldmlld2VkTWFuaWZlc3RTSEEyNTYiOiAiNzNhYmEzNTE3ZTEzMjgyYmQxNWUzYjk2ZTFlNjkzNTgwOTRjMmQ3ZmY2NjQ4ODI2YTdjNDQwMDBhZmRiNDk1NCIsCiAgInJldmlld2VkUHJlcGFyYXRpb25TSEEyNTYiOiAiZjk0MGJkYzQwOWFmY2UzYWQxMWUwMDM1NTVkNzc5ZmMzMzgzOTkxZjg2MGMxYjZhZWMzN2NmZDA3ZjE1MGY5NCIsCiAgInNjaGVtYSI6ICJjaGVycmktcnVudGltZS1wb2Mtcm9vdC1yZXZpZXdlZC1oYW5kb2ZmLzEiLAogICJzaW5nbGVQb3N0UGVyV29ya2Zsb3ciOiB0cnVlLAogICJzb3VyY2VDb21taXQiOiAiNjlhZjBjNzgwOTUxMWU2ZWYwNTJlY2JhZTdjZTY1M2ZjMjFjMjJlOSIsCiAgInNvdXJjZVRyZWUiOiAiM2I4NWI0MzlmNzY5NzE5ZjUwMmFhZDY2MzM5ZDRmNTU4NDMzOTgyOSIKfQo='
ROOT_PLAN_SCHEMA = 'cherri-runtime-poc-root-native-plan/1'
ROOT_PLAN_BYTES = 6177
ROOT_PLAN_SHA256 = '846297bfc7eb0231a3a07f8f326a20ccf05f99d2a7bfeb75fc369dc547487c43'
ROOT_PLAN_BASE64 = 'ewogICJhY3R1YWxBcnRpZmFjdCI6IG51bGwsCiAgImFjdHVhbFJ1biI6IG51bGwsCiAgImFwaVZlcnNpb24iOiAiMjAyMi0xMS0yOCIsCiAgImJlZm9yZUFuZEFmdGVyUnVuTGlzdHMiOiB7CiAgICAiZmlsdGVyIjogImZ1bGwgZXhhY3QgZmluYWwgYnJhbmNoIiwKICAgICJmb3JiaWRBbnlQcmVleGlzdGluZ1RhcmdldFdvcmtmbG93IjogdHJ1ZSwKICAgICJwYWdlIjogMSwKICAgICJwZXJQYWdlIjogMTAwLAogICAgInByZXNlcnZlT3JkZXJlZFByaW9ySWRzIjogdHJ1ZSwKICAgICJ0b3RhbEVxdWFsc1Jvd3NSZXF1aXJlZCI6IHRydWUKICB9LAogICJiaW5kaW5nIjogewogICAgImF0dGVtcHQiOiAxLAogICAgImNyZWF0ZWRBdEF0TGVhc3RJbnRlbnRNaW51c1NlY29uZHMiOiA1LAogICAgImV2ZW50IjogIndvcmtmbG93X2Rpc3BhdGNoIiwKICAgICJoZWFkU2hhIjogIjY5YWYwYzc4MDk1MTFlNmVmMDUyZWNiYWU3Y2U2NTNmYzIxYzIyZTkiLAogICAgInVuaXF1ZU5ld1J1biI6IHRydWUKICB9LAogICJtYXhpbXVtUG9zdEludm9jYXRpb25zIjogMSwKICAibmF0aXZlQWNjZXB0YW5jZSI6IGZhbHNlLAogICJwb3N0RGlzcGF0Y2hSdW5EaXNjb3ZlcnkiOiB7CiAgICAiY2xlYW51cFNlY29uZHMiOiA4LAogICAgImNsb3NpbmdSZXNlcnZlU2Vjb25kcyI6IDMwLAogICAgImRpc2NvdmVyeVNlY29uZHMiOiAxNDAsCiAgICAiaHR0cEdldFNlY29uZHMiOiAyMCwKICAgICJtYXhpbXVtR2V0SW52b2NhdGlvbnMiOiAzLAogICAgIm1heGltdW1XYWl0Q2h1bmtTZWNvbmRzIjogNSwKICAgICJzY2hlZHVsZWRPZmZzZXRzU2Vjb25kcyI6IFsKICAgICAgMCwKICAgICAgNDUsCiAgICAgIDEwMAogICAgXSwKICAgICJ3aG9sZU93bmVyU2Vjb25kcyI6IDM2MAogIH0sCiAgInByZXBhcmF0aW9uT2JzZXJ2YXRpb25zQXJlTm90RGlzcGF0Y2hPcmlnaW5hbHMiOiB0cnVlLAogICJyZWYiOiAiYWdlbnQvY2hlcnJpLXAxMHIxNS1maW5hbC1rLTUzYjhlMWEtZDRmY2VhYS0yMDI2MTIwMiIsCiAgInJlcG9zaXRvcnkiOiAiZGF2aWRwb3ZhcnNreS9jaGVycmkiLAogICJyZXF1aXJlZEFjdHVhbFJlc3BvbnNlIjogewogICAgImJvZHlCeXRlcyI6IDAsCiAgICAic3RhdHVzIjogMjA0CiAgfSwKICAicmVxdWlyZWRHYXRlUGxhbiI6IHsKICAgICJieXRlcyI6IDcxMzMsCiAgICAicGF0aCI6ICIvbW50L2RldmVsb3BtZW50L3Byb2plY3RzL2V2aWRlbmNlL2NoZXJyaS1yb290LW5hdGl2ZS1jb21wbGV0ZS1pbnRha2UtMjAyNjEyMDEvZmluYWwtcmVxdWlyZWQtZ2F0ZS1wbGFuLUs2OWFmMGM3OC1zZWFsLTAxL3BsYW4ub3JpZ2luYWwuanNvbiIsCiAgICAic2hhMjU2IjogImZlOWQ0MzA2OWZmYWFmZDRjYTYyYjAxNTcxMTE5Y2NhNzFiODZmMWE0ZThmOWY0M2IzNTc4ZTNkMzVjMDgzNDMiCiAgfSwKICAicmVxdWlyZWRJbnRlbnQiOiB7CiAgICAiYXR0ZW1wdCI6IDEsCiAgICAiZXZlbnQiOiAid29ya2Zsb3dfZGlzcGF0Y2giLAogICAgImtleSI6ICJydW50aW1lLWZpbmFsIiwKICAgICJyZWYiOiAicmVmcy9oZWFkcy9hZ2VudC9jaGVycmktcDEwcjE1LWZpbmFsLWstNTNiOGUxYS1kNGZjZWFhLTIwMjYxMjAyIiwKICAgICJyZXF1aXJlZEFydGlmYWN0cyI6IFsKICAgICAgewogICAgICAgICJrZXkiOiAicnVudGltZS1wcmVmbGlnaHQiLAogICAgICAgICJuYW1lIjogImlvczI3LXJ1bnRpbWUtcHJlZmxpZ2h0IgogICAgICB9LAogICAgICB7CiAgICAgICAgImtleSI6ICJvcmlnaW5hbC1yMjIiLAogICAgICAgICJuYW1lIjogIm9yaWdpbmFsLXIyMi1ldmlkZW5jZSIKICAgICAgfSwKICAgICAgewogICAgICAgICJrZXkiOiAicnVudGltZS1wb2MiLAogICAgICAgICJuYW1lIjogImlvczI3LXNob3J0Y3V0cy1ydW50aW1lLXBvYy1hcnRpZmFjdHMiCiAgICAgIH0KICAgIF0sCiAgICAicmVxdWlyZWRKb2JzIjogWwogICAgICAiaW9zMjctcnVudGltZS1wb2MiCiAgICBdLAogICAgInJvbGUiOiAicnVudGltZSIsCiAgICAid29ya2Zsb3dQYXRoIjogIi5naXRodWIvd29ya2Zsb3dzL2lvczI3LXNob3J0Y3V0cy1ydW50aW1lLXBvYy55bWwiLAogICAgIndvcmtmbG93U2hhMjU2IjogIjlmMjZhMzc1MjFhMzk5YjkyNGI1ZTJmNDE3MWQwZDJlYzM1MGYzZWFmOGQwNjM5MjYyYWRlZjAxOTE2MGM2NzUiCiAgfSwKICAicmV0dXJuUnVuRGV0YWlsc1BhcmFtZXRlclNlbnQiOiBmYWxzZSwKICAicnVudGltZVBvYyI6IHsKICAgICJwYXlsb2FkIjogewogICAgICAiaW5wdXRzIjogewogICAgICAgICJhbGxvd19wdWJsaWNfZml4dHVyZV9odWJzaWduIjogdHJ1ZQogICAgICB9LAogICAgICAicmVmIjogImFnZW50L2NoZXJyaS1wMTByMTUtZmluYWwtay01M2I4ZTFhLWQ0ZmNlYWEtMjAyNjEyMDIiCiAgICB9LAogICAgInB1YmxpY0ZpeHR1cmVDb3VudCI6IDUsCiAgICAicmV2aWV3ZWRQdWJsaWNGaXh0dXJlSGFzaGVzIjogewogICAgICAiQ2hlcnJpRGljdGlvbmFyeVJ1bnRpbWVQT0MiOiAiZmM3Y2UxZjNkYWEzZmZmYTMzYWIxYjFhZjVlOGM4NmM2OGZlZTE3MTlmMmY2MTIxZGJjZTZhNjYxMWJlNzQxYyIsCiAgICAgICJDaGVycmlMZWdhY3lJZlBPQyI6ICI0MzY0ZDc2YWM4ZjRmZGQxYmJlMDQ5Y2YwZjU4ZDE4MmYwNTY3NzJmNzk5MDZmMjc1NjRkNjY4NTdiODRjY2U3IiwKICAgICAgIkNoZXJyaU1lbnVSdW50aW1lUE9DIjogImEwMjE1NDFkNWQ2YTliODdhM2M4ODVmNDE5ZDFlMmYyODZhYjNlYjdiMzAwZTk4NTM3MjA5NWM5NWFkNjQ2YzAiLAogICAgICAiQ2hlcnJpUnVudGltZVBPQyI6ICJjZjVjYjU4MGE3NTgzM2ZmZDAyMmY0YzRiNGU4ZmEwZTBlNTJmMTAxYzdmNTg0ZDI3MjY4MzMwMDBhZGYwNTBiIiwKICAgICAgIkNoZXJyaVMwMUYwMUNvdmVyYWdlUE9DIjogIjRhMTNmOTBhZjJiZGMzMjZlMjRmOWRiZjc4NWY3NmExYWU0MTA0M2UxNzZiNWEzMTg4YWI3OTQ2OTRhMTlhYTMiCiAgICB9LAogICAgIndvcmtmbG93SWQiOiAzNzU3MDA4MDcsCiAgICAid29ya2Zsb3dQYXRoIjogIi5naXRodWIvd29ya2Zsb3dzL2lvczI3LXNob3J0Y3V0cy1ydW50aW1lLXBvYy55bWwiLAogICAgIndvcmtmbG93U2hhMjU2IjogIjlmMjZhMzc1MjFhMzk5YjkyNGI1ZTJmNDE3MWQwZDJlYzM1MGYzZWFmOGQwNjM5MjYyYWRlZjAxOTE2MGM2NzUiCiAgfSwKICAic2NoZWR1bGVkRGlzY292ZXJ5UHJvZmlsZSI6IHsKICAgICJieXRlcyI6IDYwMCwKICAgICJwYXRoIjogIi9tbnQvZGV2ZWxvcG1lbnQvcHJvamVjdHMvZXZpZGVuY2UvY2hlcnJpLXJvb3QtbmF0aXZlLWNvbXBsZXRlLWludGFrZS0yMDI2MTIwMS9ydW50aW1lMjA0LXNjaGVkdWxlZC1kaXNjb3ZlcnktcHJvcG9zYWwtMDIvcHJvZmlsZS5vcmlnaW5hbC5qc29uIiwKICAgICJzaGEyNTYiOiAiMDFmZTcwMjU3ZTgyMzVjZjBkMmViYmYzZTAxNGY1NjllMzdiODY3YmIwYWU4YzcyOGJkMDdkYTUxZjdhZDgzMSIKICB9LAogICJzY2hlZHVsZWREaXNjb3ZlcnlTb3VyY2UiOiB7CiAgICAiYnl0ZXMiOiA0ODQxMiwKICAgICJwYXRoIjogIi9tbnQvZGV2ZWxvcG1lbnQvcHJvamVjdHMvZXZpZGVuY2UvY2hlcnJpLXJvb3QtbmF0aXZlLWNvbXBsZXRlLWludGFrZS0yMDI2MTIwMS9ydW50aW1lMjA0LXNjaGVkdWxlZC1kaXNjb3ZlcnktcHJvcG9zYWwtMDIvY2FuZGlkYXRlL2Rpc3BhdGNoLnRlbXBsYXRlLnB5IiwKICAgICJzaGEyNTYiOiAiMmI0YjBiNmNhYmExNmI5ZmYzNTQ0ZDE1ZGZkNmZjNjA4YjQyYTYwM2NlMjYyMDRmYzZlYmZjOTIwNzBkZWNmZSIKICB9LAogICJzY2hlZHVsZWREaXNjb3ZlcnlTb3VyY2VSZXZpZXciOiB7CiAgICAiYnl0ZXMiOiA1NjcxLAogICAgInBhdGgiOiAiL21udC9kZXZlbG9wbWVudC9wcm9qZWN0cy9ldmlkZW5jZS9jaGVycmktcm9vdC1uYXRpdmUtY29tcGxldGUtaW50YWtlLTIwMjYxMjAxL3Jvb3QtcnVudGltZTAyLXJlY292ZXJ5MDMtc291cmNlLXJldmlldy0wMS9yZXN1bHQub3JpZ2luYWwuanNvbiIsCiAgICAic2hhMjU2IjogIjhmZjliZGFhMTFhMGFiOGIxNzk4Y2Q4ZTFlYWM3ZTRjOWM0MTE1N2NmMWI5Y2YwZjY1OGYzZGQ3ZjVkODBhN2UiCiAgfSwKICAic2NoZW1hIjogImNoZXJyaS1ydW50aW1lLXBvYy1yb290LW5hdGl2ZS1wbGFuLzEiLAogICJzaWduaW5nQXV0aG9yaXR5Rm9ybWF0IjogInJvb3QtcmV2aWV3ZWQtbmF0aXZlLXBsYW4vMSIsCiAgInNpZ25pbmdPcmlnaW5hbFJvbGVzIjogWwogICAgImhhbmRvZmYiLAogICAgInBsYW4iLAogICAgInJlcXVlc3QiLAogICAgImludGVudCIsCiAgICAicmVzdWx0IiwKICAgICJiaW5kaW5nIiwKICAgICJwcmUtZGlzcGF0Y2gtcnVucyIsCiAgICAiYmluZGluZy1ydW5zIgogIF0sCiAgInNvdXJjZUNvbW1pdCI6ICI2OWFmMGM3ODA5NTExZTZlZjA1MmVjYmFlN2NlNjUzZmMyMWMyMmU5IiwKICAic291cmNlRmlsZXMiOiA4NjA3LAogICJzb3VyY2VNYXAiOiB7CiAgICAiYnl0ZXMiOiAyNDY4NDExLAogICAgInBhdGgiOiAiL21udC9kZXZlbG9wbWVudC9wcm9qZWN0cy9ldmlkZW5jZS9jaGVycmktcm9vdC1uYXRpdmUtY29tcGxldGUtaW50YWtlLTIwMjYxMjAxL2ZpbmFsLUstUzUzYjgtRGQ0ZmNlYWFhLUIwMS1wdWJsaWNhdGlvbi0wMS9wdWJsaXNoZWQtZmlsZS1tYXAub3JpZ2luYWwuanNvbiIsCiAgICAic2hhMjU2IjogIjcxNGIwYjY5OWIzYzQ3MGE2YmFmNmFlY2Q3NjgyMzZlMGE3MWE0MmVjYjQ3ZmY3NzJlYTM1NjRmOWUxYjllNDgiCiAgfSwKICAic291cmNlUGFyZW50cyI6IFsKICAgICJlOGU2OWE0YjJjNGI5NTljMzQwMGE2NDUzZDZkYjM2Y2RjOTY4ZjE1IgogIF0sCiAgInNvdXJjZVB1YmxpY2F0aW9uIjogewogICAgImJ5dGVzIjogNzIwNiwKICAgICJwYXRoIjogIi9tbnQvZGV2ZWxvcG1lbnQvcHJvamVjdHMvZXZpZGVuY2UvY2hlcnJpLXJvb3QtbmF0aXZlLWNvbXBsZXRlLWludGFrZS0yMDI2MTIwMS9maW5hbC1LLVM1M2I4LURkNGZjZWFhYS1CMDEtcHVibGljYXRpb24tMDEvcmVzdWx0Lm9yaWdpbmFsLmpzb24iLAogICAgInNoYTI1NiI6ICI1OWEzNGY0NWRkNTljNWM0NDNjN2E1OGNkZjg1ZWRkYzY0ZjA5NTJkZDFiYzJkZGJiZjc2ZWVjODJkMTU5OTQwIgogIH0sCiAgInNvdXJjZVRyZWUiOiAiM2I4NWI0MzlmNzY5NzE5ZjUwMmFhZDY2MzM5ZDRmNTU4NDMzOTgyOSIsCiAgInRyYW5zcG9ydFByb2ZpbGUiOiB7CiAgICAiYnl0ZXMiOiA3NjYsCiAgICAicGF0aCI6ICIvbW50L2RldmVsb3BtZW50L3Byb2plY3RzL2V2aWRlbmNlL2NoZXJyaS1yb290LW5hdGl2ZS1jb21wbGV0ZS1pbnRha2UtMjAyNjEyMDEvY2ktcnVudGltZXBvYy1kaXNwYXRjaDIwNC10ZW1wbGF0ZS0wMS90cmFuc3BvcnQtcHJvZmlsZS5vcmlnaW5hbC5qc29uIiwKICAgICJzaGEyNTYiOiAiNmJjMzZkMTI1Nzc3NTAwYjExYjBhYzYxMDc0ZTNhY2M4NzY1NmNhMWM2NzA5ZjQyYzg4MTE2OWQzN2JjYjY4YyIKICB9LAogICJ0cmFuc3BvcnRUZW1wbGF0ZSI6IHsKICAgICJieXRlcyI6IDI0MTksCiAgICAicGF0aCI6ICIvbW50L2RldmVsb3BtZW50L3Byb2plY3RzL2V2aWRlbmNlL2NoZXJyaS1yb290LW5hdGl2ZS1jb21wbGV0ZS1pbnRha2UtMjAyNjEyMDEvY2ktcnVudGltZXBvYy1kaXNwYXRjaDIwNC10ZW1wbGF0ZS0wMS9yZXN1bHQub3JpZ2luYWwuanNvbiIsCiAgICAic2hhMjU2IjogIjMxYzMzNzY2MmJmYmZkMGM0ZGM1NDkwNjhhN2QwMmYzNDlkZjFlODgxNWQxZDY0NTliOGVkZDUwMDU3MjU2OTEiCiAgfSwKICAidHJhbnNwb3J0VGVtcGxhdGVSZXZpZXciOiB7CiAgICAiYnl0ZXMiOiAyMTQ1LAogICAgInBhdGgiOiAiL21udC9kZXZlbG9wbWVudC9wcm9qZWN0cy9ldmlkZW5jZS9jaGVycmktcm9vdC1uYXRpdmUtY29tcGxldGUtaW50YWtlLTIwMjYxMjAxL2NpLXJ1bnRpbWVwb2MtZGlzcGF0Y2gyMDQtdGVtcGxhdGUtMDEvZG9jcy1pbmRlcGVuZGVudC1zb3VyY2UtcmV2aWV3LTAxL3Jlc3VsdC5vcmlnaW5hbC5qc29uIiwKICAgICJzaGEyNTYiOiAiMWRiZWYzZjYyNGNhNjc4OGRkZDA3ZGY0NDE3OWYwNGEyMjZkNzM2MzA3N2M0OWE2YzA0YzY3ZDRlMWM5MTY5YiIKICB9LAogICJ3b3JrZmxvd0lkZW50aXR5UnVuIjogewogICAgImlkIjogNDU5OTA2OTY4MjksCiAgICAic2NvcGUiOiAiSGlzdG9yaWNhbCB3b3JrZmxvdyBpZGVudGl0eSBvbmx5OyBubyBjdXJyZW50LUsgZXhlY3V0aW9uIGNyZWRpdC4iLAogICAgIndvcmtmbG93SWQiOiAzNzU3MDA4MDcKICB9Cn0K'
AUTHORITY_MAX_BYTES = 4194304
SIGNING_AUTHORITY_FORMAT = "root-reviewed-native-plan/1"
SIGNING_ORIGINAL_ROLES = ("handoff", "plan", "request", "intent", "result",
                          "binding", "pre-dispatch-runs", "binding-runs")
PUBLIC_FIXTURE_NAMES = (
    "CherriDictionaryRuntimePOC", "CherriLegacyIfPOC", "CherriMenuRuntimePOC",
    "CherriRuntimePOC", "CherriS01F01CoveragePOC",
)
TOKEN_VARIABLE = "CHERRI_FINAL_CI_TOKEN"
TARGET_WORKFLOW = ".github/workflows/ios27-shortcuts-runtime-poc.yml"
TARGET_WORKFLOW_BYTES = 5252
TARGET_WORKFLOW_SHA256 = "9f26a37521a399b924b5e2f4171d0d2ec350f3eaf8d0639262adef019160c675"
TARGET_WORKFLOW_BLOB = "0fd8a2ebf3b77273e45e3df5409fca649e9c76c3"
WORKFLOW = ".github/workflows/p10r15-runtimepoc-dispatch.yml"
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-runtimepoc-dispatch-K-69af0c78-20261202'
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/runtimepoc_dispatch/dispatch.py",
    "tools/ci/runtimepoc_dispatch/http_original.py",
    "tools/ci/runtimepoc_dispatch/owned_source_process.py",
)
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
GET_SECONDS = 20
POST_SECONDS = 30
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
RUN_DISCOVERY_MAX_GETS = 3
RUN_DISCOVERY_OFFSETS_SECONDS = (0, 45, 100)
RUN_DISCOVERY_WAIT_CHUNK_SECONDS = 5
RUN_DISCOVERY_SECONDS = 140
RUN_DISCOVERY_PROFILE = {
    "maximumGetInvocations": RUN_DISCOVERY_MAX_GETS,
    "scheduledOffsetsSeconds": list(RUN_DISCOVERY_OFFSETS_SECONDS),
    "maximumWaitChunkSeconds": RUN_DISCOVERY_WAIT_CHUNK_SECONDS,
    "discoverySeconds": RUN_DISCOVERY_SECONDS,
    "httpGetSeconds": GET_SECONDS, "wholeOwnerSeconds": WHOLE_SECONDS,
    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
}
MAX_FILE_BYTES = 64*1024*1024
MAX_API_RESPONSE_BYTES = 1024*1024
MAX_ARTIFACT_BYTES = 256*1024*1024
MAX_ARTIFACT_MEMBERS = 2048

helper_bytes = (P/"owned_source_process.py").read_bytes()
if hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_467_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("cherri_final_ci_dispatch_owned_process", P/"owned_source_process.py")
owned = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = owned
spec.loader.exec_module(owned)

def require(condition, code):
    if not condition:
        raise owned.OwnerAbort(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
            info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


class DispatchOwner:
    def __init__(self, worktree, output, budget):
        self.worktree, self.out, self.budget = worktree, output, budget
        self.commands = output/"commands"
        self.commands.mkdir(mode=0o700)
        self.rows = []
        self.counter = 0
        # No token is forwarded to Git. Environment values and Git config
        # are never recorded. Only the fixed HTTP child receives the scoped
        # ephemeral token through its unrecorded private environment.
        allowed = ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL",
                   "TMPDIR", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL")
        self.env = {key: os.environ[key] for key in allowed if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false",
                        GIT_CONFIG_NOSYSTEM="1", LC_ALL="C", TZ="UTC")
        self.git_base = ["/usr/bin/git", "--no-replace-objects",
                         "-c", "gc.auto=0", "-c", "maintenance.auto=false",
                         "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false",
                         "-c", "push.followTags=false", "-c", "http.followRedirects=false"]

    def monitor(self):
        self.budget.check()

    def read(self, path):
        self.budget.check()
        path = Path(path)
        before = path.lstat()
        require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
                0 <= before.st_size <= MAX_FILE_BYTES, "BOUNDED_REGULAR_INPUT")
        chunks, size = [], 0
        with path.open("rb") as stream:
            while True:
                self.budget.check()
                chunk = stream.read(1024 * 1024)
                if not chunk:
                    break
                size += len(chunk)
                require(size <= MAX_FILE_BYTES, "INPUT_SIZE_CHANGED")
                chunks.append(chunk)
        raw = b"".join(chunks)
        require(identity(before) == identity(path.lstat()) and len(raw) == before.st_size,
                "INPUT_CHANGED_DURING_READ")
        self.budget.check()
        return raw

    def command(self, label, args, seconds=METADATA_SECONDS, finalizing=False):
        self.budget.check()
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        argv = self.git_base + ["-C", str(self.worktree)] + list(args)
        row = owned.run_owned(argv, cwd=self.worktree, env=self.env,
                              output=self.commands, name=name, budget=self.budget,
                              seconds=seconds, monitor=self.monitor,
                              post_reserve=0 if finalizing else CLOSING_RESERVE_SECONDS)
        self.rows.append(row)
        owned.require_success(row)
        require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("signals", []) == [] and
                row["cleanup"].get("errors", []) == [] and
                row.get("streamHashIncomplete", False) is False and
                all(row[key]["complete"] for key in ("stdout", "stderr")),
                "EXACT_PROCESS_AND_STREAM_CLOSURE")
        return row, self.read(self.commands/(name+".stdout.original"))

    def git(self, *args, finalizing=False):
        return self.command("git", args, finalizing=finalizing)[1]

    def snapshot(self, finalizing=False):
        self.budget.check()
        w = self.worktree
        require(w.resolve(strict=True) == w and (w/".git").is_dir() and not (w/".git").is_symlink(), "ORDINARY_SOURCE_REQUIRED")
        require(not (w/".git/objects/info/alternates").exists() and not (w/".git/info/grafts").exists(), "NO_ALTERNATES_OR_GRAFTS")
        require(not self.git("replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        metadata = {}
        for key, args in (("head", ("rev-parse", "HEAD")), ("tree", ("rev-parse", "HEAD^{tree}")),
                          ("branch", ("branch", "--show-current")), ("status", ("status", "--porcelain=v1", "--untracked-files=all"))):
            raw = self.git(*args, finalizing=finalizing).decode()
            metadata[key] = raw if key == "status" else raw.strip()
        tracked = {}
        listing = self.git("ls-tree", "-rz", "--full-tree", "HEAD", finalizing=finalizing)
        for index, line in enumerate(listing.split(b"\0")):
            if not line:
                continue
            self.budget.check()
            if index % 128 == 0:
                self.monitor()
            left, name = line.split(b"\t", 1)
            mode, kind, blob = left.decode().split()
            name = name.decode()
            require(kind == "blob" and mode in ("100644", "100755", "120000"), "TRACKED_FILE_KIND")
            path = w/name
            info = path.lstat()
            if mode == "120000":
                require(stat.S_ISLNK(info.st_mode), "TRACKED_LINK_KIND")
                raw = os.fsencode(os.readlink(path))
            else:
                require(stat.S_ISREG(info.st_mode) and bool(info.st_mode & 0o111) == (mode == "100755"), "TRACKED_FILE_MODE")
                raw = self.read(path)
            require(hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == blob, "PHYSICAL_GIT_BLOB_MISMATCH")
            tracked[name] = {"mode": mode, "blob": blob, "bytes": len(raw), "sha256": sha(raw)}
        metadata["trackedPhysicalInputs"] = tracked
        return metadata

    def api(self, operation, label, token, finalizing=False):
        self.budget.check()
        require(operation in ("source-ref", "source-commit", "workflow-file", "workflow-info", "branch-runs", "dispatch") and
                re.fullmatch(r"[a-z0-9-]{1,48}", label) is not None, "FIXED_API_OPERATION")
        require(sha(self.read(P/"http_original.py")) == HTTP_OWNER_SHA256, "EXACT_HTTP_CHILD")
        if operation == "dispatch":
            require(self.dispatch_ready is True and self.post_invocations == 0, "SOLE_POST_AFTER_PREFLIGHT")
            self.dispatch_ready = False
            self.post_invocations += 1
        method, path, body = request_plan(operation)
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        request_pin = owned.original(self.out/(name+".request.original.json"), {
            "operation": operation, "method": method, "url": "https://api.github.com"+path,
            "apiVersion": API_VERSION, "body": json.loads(body) if body else None,
            "bodyBytes": len(body), "bodySHA256": sha(body),
            "authorizationHeaderRetained": False, "retryAllowed": False})
        environment = dict(self.env)
        environment[TOKEN_VARIABLE] = token
        row = None
        try:
            row = owned.run_owned(
                ["/usr/bin/python3", "-I", "-B", str(P/"http_original.py"), operation],
                cwd=P.parents[2], env=environment, output=self.commands, name=name,
                budget=self.budget, seconds=POST_SECONDS if operation == "dispatch" else GET_SECONDS,
                monitor=self.monitor, post_reserve=0 if finalizing else CLOSING_RESERVE_SECONDS)
        finally:
            environment.pop(TOKEN_VARIABLE, None)
            if row is not None:
                self.rows.append(row)
        owned.require_success(row)
        require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("signals", []) == [] and row["cleanup"].get("errors", []) == [] and
                row.get("streamHashIncomplete", False) is False and
                all(row[key]["complete"] for key in ("stdout", "stderr")), "EXACT_HTTP_PROCESS_CLOSURE")
        stdout = self.read(self.commands/(name+".stdout.original"))
        require(not self.read(self.commands/(name+".stderr.original")) and
                len(stdout) <= 2*1024*1024 and token.encode() not in stdout, "SAFE_HTTP_CHILD_STREAMS")
        envelope = strict_json(stdout)
        require(envelope["schema"] == "cherri-final-ci-http-original/1" and
                envelope["operation"] == operation and envelope["method"] == method and
                envelope["host"] == "api.github.com" and envelope["path"] == path and
                envelope["apiVersion"] == API_VERSION and
                envelope["requestBodyBytes"] == len(body) and envelope["requestBodySHA256"] == sha(body) and
                envelope["requestInvoked"] is True and envelope["requestCount"] == 1 and
                envelope["error"] is None and envelope["redirectsFollowed"] == envelope["retries"] == 0 and
                envelope["credentialOrEnvironmentRecorded"] is False, "EXACT_HTTP_ORIGINAL")
        raw = base64.b64decode(envelope["responseBase64"], validate=True)
        require(len(raw) == envelope["responseBytes"] <= MAX_API_RESPONSE_BYTES and
                sha(raw) == envelope["responseSHA256"] and token.encode() not in raw, "SAFE_RESPONSE_BYTES")
        response_pin = owned.original(self.out/(name+".response.original.json"), raw)
        status = envelope["responseStatus"]
        require(type(status) is int and 100 <= status <= 599, "ACTUAL_HTTP_STATUS")
        self.api_rows.append({"operation": operation, "label": label, "status": status,
            "request": request_pin, "response": response_pin, "processName": row["name"]})
        return status, raw


def context(budget):
    budget.check()
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and
            env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and
            env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]{0,19}", env.get("GITHUB_RUN_ID", "")) is not None and
            re.fullmatch(r"[a-f0-9]{40}", env.get("GITHUB_SHA", "")) is not None and
            env.get("GITHUB_WORKFLOW_SHA") == env["GITHUB_SHA"] and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY+"/"+WORKFLOW+"@"+CONTROLLER_REF,
            "EXACT_DISPATCH_CREATE_EVENT")
    require(platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64") and
            env.get("RUNNER_ARCH") == "ARM64" and os.getuid() != 0, "UNPRIVILEGED_LINUX_OWNER")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    event_info = event_path.lstat()
    require(stat.S_ISREG(event_info.st_mode) and not event_path.is_symlink() and
            0 < event_info.st_size <= 1024 * 1024, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_info) == identity(event_path.lstat()), "STABLE_CREATE_EVENT")
    event = json.loads(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_BRANCH_EVENT")
    workspace, temporary = (Path(env[key]) for key in ("GITHUB_WORKSPACE", "RUNNER_TEMP"))
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
                not path.is_symlink(), "REAL_RUNNER_ROOT")
    controller, producer = workspace/"controller", workspace/"producer"
    require(Path(__file__).resolve().parents[3] == controller and
            controller.resolve(strict=True) == controller and
            producer.resolve(strict=True) == producer and controller != producer,
            "DISTINCT_ORDINARY_CHECKOUTS")
    output = temporary/("cherri-runtimepoc-dispatch-"+env["GITHUB_RUN_ID"]+"-1")/"evidence"
    require(not output.parent.exists(), "FRESH_DISPATCH_OUTPUT")
    output.mkdir(parents=True, mode=0o700)
    return {"runId": env["GITHUB_RUN_ID"], "runAttempt": 1,
            "controllerSha": env["GITHUB_SHA"], "controller": controller,
            "producer": producer, "output": output, "eventRaw": event_raw,
            "workflowRef": env["GITHUB_WORKFLOW_REF"], "workflowSha": env["GITHUB_WORKFLOW_SHA"]}


def strict_json(raw):
    def pairs(rows):
        value = {}
        for key, entry in rows:
            require(key not in value, "DUPLICATE_JSON_KEY")
            value[key] = entry
        return value
    def invalid_constant(_value):
        raise owned.OwnerAbort("NONFINITE_JSON_VALUE")
    return json.loads(raw, object_pairs_hook=pairs, parse_constant=invalid_constant)


def request_plan(operation):
    paths = {
        "source-ref": API_PREFIX + "/git/ref/heads/" + quote(SOURCE_BRANCH, safe="/"),
        "source-commit": API_PREFIX + "/git/commits/" + SOURCE,
        "workflow-file": API_PREFIX + "/contents/.github/workflows/ios27-shortcuts-runtime-poc.yml?ref=" + SOURCE,
        "workflow-info": API_PREFIX + "/actions/workflows/ios27-shortcuts-runtime-poc.yml",
        "dispatch": API_PREFIX + "/actions/workflows/ios27-shortcuts-runtime-poc.yml/dispatches",
        "branch-runs": API_PREFIX + "/actions/runs?branch=" + quote(SOURCE_BRANCH, safe="") + "&per_page=100&page=1",
    }
    require(operation in paths, "FIXED_API_SELECTION")
    body = (json.dumps({"ref": SOURCE_BRANCH, "inputs": {"allow_public_fixture_hubsign": True}},
                       sort_keys=True, separators=(",", ":")) + "\n").encode() if operation == "dispatch" else b""
    return ("POST" if operation == "dispatch" else "GET"), paths[operation], body


def validate_bindings():
    require(type(SOURCE) is str and re.fullmatch(r"[a-f0-9]{40}", SOURCE) is not None and
            type(SOURCE_TREE) is str and re.fullmatch(r"[a-f0-9]{40}", SOURCE_TREE) is not None,
            "FINAL_IMPLEMENTATION_UNBOUND")
    require(type(SOURCE_BRANCH) is str and
            re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,180}", SOURCE_BRANCH) is not None and
            not SOURCE_BRANCH.startswith("refs/") and not SOURCE_BRANCH.endswith(("/", ".", ".lock")) and
            ".." not in SOURCE_BRANCH and "//" not in SOURCE_BRANCH, "FINAL_REF_UNBOUND")
    require(type(SOURCE_PARENTS) is list and 1 <= len(SOURCE_PARENTS) <= 8 and
            len(SOURCE_PARENTS) == len(set(SOURCE_PARENTS)) and
            all(type(x) is str and re.fullmatch(r"[a-f0-9]{40}", x) is not None for x in SOURCE_PARENTS) and
            type(SOURCE_FILE_COUNT) is int and 1 <= SOURCE_FILE_COUNT <= 20000, "FINAL_FULL_SOURCE_UNBOUND")
    require(type(CONTROLLER_REF) is str and CONTROLLER_REF.startswith("refs/heads/probe/") and
            CONTROLLER_REF != "refs/heads/"+SOURCE_BRANCH and
            re.fullmatch(r"refs/heads/probe/[A-Za-z0-9][A-Za-z0-9._/-]{0,160}", CONTROLLER_REF) is not None and
            not CONTROLLER_REF.endswith(("/", ".", ".lock")) and
            ".." not in CONTROLLER_REF and "//" not in CONTROLLER_REF, "CONTROLLER_REF_UNBOUND")
    for schema, size, digest, encoded in (
            (ROOT_HANDOFF_SCHEMA, ROOT_HANDOFF_BYTES, ROOT_HANDOFF_SHA256, ROOT_HANDOFF_BASE64),
            (ROOT_PLAN_SCHEMA, ROOT_PLAN_BYTES, ROOT_PLAN_SHA256, ROOT_PLAN_BASE64)):
        require(type(schema) is str and 1 <= len(schema) <= 200 and
                type(size) is int and 0 < size <= AUTHORITY_MAX_BYTES and
                type(digest) is str and re.fullmatch(r"[a-f0-9]{64}", digest) is not None and
                type(encoded) is str and len(encoded) == 4*((size+2)//3),
                "ROOT_REVIEWED_AUTHORITY_UNBOUND")


def validate_ref(status, raw):
    require(status == 200, "SOURCE_REF_HTTP200")
    value = strict_json(raw)
    require(value["ref"] == "refs/heads/"+SOURCE_BRANCH and
            value["object"]["type"] == "commit" and value["object"]["sha"] == SOURCE, "EXACT_FROZEN_FINAL_REF")
    return value


def verify_child_binding(owner):
    raw = owner.read(P/"http_original.py")
    require(sha(raw) == HTTP_OWNER_SHA256, "EXACT_ACTIVE_HTTP_OWNER")
    values = {}
    for node in ast.parse(raw).body:
        if isinstance(node, ast.Assign) and len(node.targets) == 1 and isinstance(node.targets[0], ast.Name):
            if node.targets[0].id in ("FINAL_IMPLEMENTATION", "FINAL_REF", "REPOSITORY", "API_VERSION",
                                      "TOKEN_VARIABLE", "GET_SECONDS", "POST_SECONDS", "MAX_RESPONSE_BYTES"):
                values[node.targets[0].id] = ast.literal_eval(node.value)
    require(values == {"FINAL_IMPLEMENTATION": SOURCE, "FINAL_REF": SOURCE_BRANCH, "REPOSITORY": REPOSITORY,
                       "API_VERSION": API_VERSION, "TOKEN_VARIABLE": TOKEN_VARIABLE,
                       "GET_SECONDS": GET_SECONDS, "POST_SECONDS": POST_SECONDS,
                       "MAX_RESPONSE_BYTES": MAX_API_RESPONSE_BYTES}, "EXACT_PARENT_CHILD_BINDING")
    return raw



def utc_now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="microseconds").replace("+00:00", "Z")


def utc_value(value):
    require(type(value) is str, "AUTHORITY_TIMESTAMP_TYPE")
    match = re.fullmatch(r"(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})", value)
    require(match is not None, "AUTHORITY_RFC3339_TIMESTAMP")
    try:
        zone = "+00:00" if match[3] == "Z" else match[3]
        instant = datetime.datetime.fromisoformat(match[1]+zone).astimezone(datetime.timezone.utc)
        delta = instant-datetime.datetime(1970, 1, 1, tzinfo=datetime.timezone.utc)
        # Preserve nanosecond ordering without a floating-point timestamp.
        return (delta.days*86400+delta.seconds)*1000000000 + int((match[2] or "").ljust(9, "0"))
    except (ValueError, OverflowError):
        raise owned.OwnerAbort("AUTHORITY_RFC3339_TIMESTAMP")


def retain_signing_original(owner, role, value):
    require(role in SIGNING_ORIGINAL_ROLES and role not in owner.signing_authority,
            "SINGLE_ORIGINAL_SIGNING_ROLE")
    directory = owner.out/"signing-authority"
    if not directory.exists():
        directory.mkdir(mode=0o700)
    require(directory.is_dir() and not directory.is_symlink(), "OWNED_SIGNING_ORIGINAL_DIRECTORY")
    pin = owned.original(directory/(role+".original.json"), value)
    owner.signing_authority[role] = {"path": "signing-authority/"+role+".original.json", **pin}
    return pin


def reviewed_signing_authority(owner, ctx, workflow_id):
    objects = {}
    for role, schema, size, digest, encoded in (
            ("handoff", ROOT_HANDOFF_SCHEMA, ROOT_HANDOFF_BYTES, ROOT_HANDOFF_SHA256, ROOT_HANDOFF_BASE64),
            ("plan", ROOT_PLAN_SCHEMA, ROOT_PLAN_BYTES, ROOT_PLAN_SHA256, ROOT_PLAN_BASE64)):
        raw = base64.b64decode(encoded, validate=True)
        require(len(raw) == size <= AUTHORITY_MAX_BYTES and sha(raw) == digest,
                "EXACT_ROOT_REVIEWED_AUTHORITY_BYTES")
        value = strict_json(raw)
        require(type(value) is dict and value.get("schema") == schema,
                "EXACT_ROOT_REVIEWED_AUTHORITY_SCHEMA")
        retain_signing_original(owner, role, raw)
        objects[role] = value
    handoff, plan = objects["handoff"], objects["plan"]
    require(plan.get("postDispatchRunDiscovery") == RUN_DISCOVERY_PROFILE,
            "EXACT_REVIEWED_RUN_DISCOVERY_PROFILE")
    require(handoff.get("planSha256") == ROOT_PLAN_SHA256 and
            handoff.get("fullScriptAndPlanReviewed") is True and
            handoff.get("remoteRefVerified") is True and
            handoff.get("singlePostPerWorkflow") is True and
            handoff.get("nativeRerunsOrCancellation") is False, "ROOT_REVIEWED_NATIVE_PLAN_CHAIN")
    for value in (handoff, plan):
        require(value.get("sourceCommit") == SOURCE and value.get("sourceTree") == SOURCE_TREE and
                value.get("ref") == SOURCE_BRANCH, "ROOT_REVIEWED_FINAL_SOURCE")
    cases = handoff.get("allowedCases")
    require(type(cases) is list and all(type(value) is str for value in cases) and
            cases.count("ios27-runtime-poc") == 1, "EXPLICIT_RUNTIME_POC_AUTHORIZATION")
    require(utc_value(handoff.get("recordedUTC")) <= utc_value(utc_now()), "ROOT_REVIEW_PRECEDES_DISPATCH")
    request_raw = request_plan("dispatch")[2]
    request = strict_json(request_raw)
    require(set(request) == {"ref", "inputs"} and request["ref"] == SOURCE_BRANCH and
            type(request["inputs"]) is dict and set(request["inputs"]) == {"allow_public_fixture_hubsign"} and
            request["inputs"]["allow_public_fixture_hubsign"] is True, "EXACT_EXPLICIT_PUBLIC_SIGNING_REQUEST")
    poc = plan.get("runtimePoc")
    require(type(poc) is dict and type(poc.get("workflowId")) is int and
            poc["workflowId"] == workflow_id and poc.get("workflowPath") == TARGET_WORKFLOW and
            poc.get("workflowSha256") == TARGET_WORKFLOW_SHA256 and
            type(poc.get("payload")) is dict and
            json.dumps(poc["payload"], sort_keys=True, separators=(",", ":")) ==
            json.dumps(request, sort_keys=True, separators=(",", ":")), "ROOT_PLAN_WORKFLOW_AND_REQUEST")
    reviewed = poc.get("reviewedPublicFixtureHashes")
    require(type(poc.get("publicFixtureCount")) is int and
            poc["publicFixtureCount"] == len(PUBLIC_FIXTURE_NAMES) and
            type(reviewed) is dict and set(reviewed) == set(PUBLIC_FIXTURE_NAMES),
            "EXACT_FIVE_PUBLIC_FIXTURE_INVENTORY")
    for name in PUBLIC_FIXTURE_NAMES:
        digest = reviewed[name]
        raw = owner.read(ctx["producer"]/("tests/runtime_poc/"+name+".cherri"))
        require(type(digest) is str and re.fullmatch(r"[a-f0-9]{64}", digest) is not None and
                sha(raw) == digest, "EXACT_REVIEWED_PUBLIC_FIXTURE_SOURCE")
    retain_signing_original(owner, "request", request_raw)
    return handoff, request, request_raw


def signing_run_list(status, raw):
    require(status == 200, "SIGNING_RUN_LIST_HTTP200")
    value = strict_json(raw)
    require(type(value) is dict and type(value.get("total_count")) is int and
            0 <= value["total_count"] <= 100 and type(value.get("workflow_runs")) is list and
            len(value["workflow_runs"]) == value["total_count"], "COMPLETE_BRANCH_FILTERED_RUN_LIST")
    rows, seen = value["workflow_runs"], set()
    for row in rows:
        require(type(row) is dict and type(row.get("id")) is int and 0 < row["id"] < 2**63 and
                row["id"] not in seen and type(row.get("workflow_id")) is int and
                0 < row["workflow_id"] < 2**63 and type(row.get("repository")) is dict and
                row["repository"].get("full_name") == REPOSITORY and
                row.get("head_branch") == SOURCE_BRANCH and type(row.get("head_sha")) is str and
                re.fullmatch(r"[a-f0-9]{40}", row["head_sha"]) is not None,
                "BRANCH_RUN_LIST_ORIGINAL_IDENTITY")
        seen.add(row["id"])
    return rows


def bind_unique_runtime_run(owner, rows, prior_ids, workflow_id, request_raw, intent, result):
    prior = set(prior_ids)
    matching = [row for row in rows if row["id"] not in prior and
                row["workflow_id"] == workflow_id and row["head_sha"] == SOURCE]
    require(len(matching) == 1, "SINGLE_NEW_RUNTIME_POC_RUN")
    row = matching[0]
    run_id = row["id"]
    require(type(row.get("run_attempt")) is int and row["run_attempt"] == 1 and
            row.get("event") == "workflow_dispatch" and row.get("path") == TARGET_WORKFLOW and
            row.get("url") == "https://api.github.com"+API_PREFIX+"/actions/runs/"+str(run_id) and
            row.get("html_url") == "https://github.com/"+REPOSITORY+"/actions/runs/"+str(run_id),
            "EXACT_NEW_RUNTIME_POC_RUN_IDENTITY")
    created = utc_value(row.get("created_at"))
    before_post = utc_value(intent["beforePostUtc"])
    require(created >= before_post-5*1000000000, "RUN_CREATED_WITHIN_ORIGINAL_FIVE_SECOND_RULE")
    bound_utc = utc_now()
    require(before_post <= utc_value(result["recordedUtc"]) <= utc_value(bound_utc),
            "ACTUAL_DISPATCH_AUTHORITY_CHRONOLOGY")
    binding = {
        "sourceCommit": SOURCE, "sourceTree": SOURCE_TREE, "runId": run_id, "attempt": 1,
        "workflowId": workflow_id, "dispatchCount": 1, "case": "ios27-runtime-poc",
        "event": "workflow_dispatch", "headBranch": SOURCE_BRANCH, "workflowPath": TARGET_WORKFLOW,
        "requestSha256": sha(request_raw), "inputs": {"allow_public_fixture_hubsign": True},
        "createdAt": row["created_at"], "boundUtc": bound_utc,
    }
    retain_signing_original(owner, "binding", binding)
    return {"id": run_id, "run_url": row["url"], "html_url": row["html_url"]}

def discover_runtime_run(owner, token, prior_ids, workflow_id, request_raw, intent,
                         result, accepted_monotonic):
    """Observe the accepted POST at fixed offsets; never retry that POST."""
    require(owner.post_invocations == 1 and result.get("accepted204") is True,
            "DISCOVERY_REQUIRES_ONE_ACCEPTED_POST")
    started = time.monotonic()
    require(type(accepted_monotonic) is float and 0 < accepted_monotonic <= started,
            "DISCOVERY_ACCEPTED_MONOTONIC")
    require(len(RUN_DISCOVERY_OFFSETS_SECONDS) == RUN_DISCOVERY_MAX_GETS,
            "EXACT_DISCOVERY_SCHEDULE")
    deadline = min(accepted_monotonic + RUN_DISCOVERY_SECONDS,
                   owner.budget.deadline - CLOSING_RESERVE_SECONDS)
    owner.run_discovery = {
        "profile": dict(RUN_DISCOVERY_PROFILE), "startedUTC": utc_now(),
        "accepted204RecordedUTC": result["recordedUtc"],
        "observations": [], "selectedObservation": None,
        "postInvocations": owner.post_invocations,
    }
    try:
        for ordinal, offset in enumerate(RUN_DISCOVERY_OFFSETS_SECONDS, 1):
            scheduled = accepted_monotonic + offset
            while True:
                now = time.monotonic()
                # Keep each remaining complete GET and its cleanup within both
                # the discovery ceiling and the original whole-owner reserve.
                for remaining_offset in RUN_DISCOVERY_OFFSETS_SECONDS[ordinal - 1:]:
                    due = max(now, accepted_monotonic + remaining_offset)
                    require(due + GET_SECONDS + CLEANUP_SECONDS <= deadline,
                            "RUN_DISCOVERY_SCHEDULE_RESERVE")
                    owner.budget.check(
                        reserve=due - now + GET_SECONDS + CLEANUP_SECONDS +
                                CLOSING_RESERVE_SECONDS)
                wait = scheduled - now
                if wait <= 0:
                    break
                time.sleep(min(RUN_DISCOVERY_WAIT_CHUNK_SECONDS, wait))
            owner.budget.check(reserve=GET_SECONDS + CLEANUP_SECONDS + CLOSING_RESERVE_SECONDS)
            require(time.monotonic() + GET_SECONDS + CLEANUP_SECONDS <= deadline,
                    "RUN_DISCOVERY_GET_RESERVE")
            requested = time.monotonic()
            status, raw = owner.api("branch-runs", "branch-runs-after-post-%02d" % ordinal, token)
            observation = {
                "ordinal": ordinal, "scheduledOffsetSeconds": offset,
                "actualRequestOffsetSeconds": requested - accepted_monotonic,
                "recordedUTC": utc_now(),
                "apiOriginal": owner.api_rows[-1], "matchingRuns": None,
            }
            owner.run_discovery["observations"].append(observation)
            require(time.monotonic() <= deadline, "RUN_DISCOVERY_DEADLINE")
            rows = signing_run_list(status, raw)
            prior = set(prior_ids)
            matching = [row for row in rows if row["id"] not in prior and
                        row["workflow_id"] == workflow_id and row["head_sha"] == SOURCE]
            observation["matchingRuns"] = len(matching)
            # Bind immediately when nonempty. The unchanged strict binder rejects
            # ambiguity and every invalid identity without any further GET.
            if matching or ordinal == RUN_DISCOVERY_MAX_GETS:
                retain_signing_original(owner, "binding-runs", raw)
                bound = bind_unique_runtime_run(owner, rows, prior_ids, workflow_id,
                                                request_raw, intent, result)
                owner.run_discovery["selectedObservation"] = ordinal
                return bound
        raise owned.OwnerAbort("SINGLE_NEW_RUNTIME_POC_RUN")
    finally:
        owner.run_discovery["finishedUTC"] = utc_now()
        owner.run_discovery["elapsedSeconds"] = time.monotonic() - started
        owner.run_discovery["elapsedSinceAccepted204Seconds"] = time.monotonic() - accepted_monotonic


def seal(owner, report, result_pin):
    owner.budget.check()
    rows, total = [], 0
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        info = path.lstat()
        if stat.S_ISDIR(info.st_mode):
            continue
        name = path.relative_to(owner.out).as_posix()
        require(".git" not in path.relative_to(owner.out).parts and
                name not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                stat.S_ISREG(info.st_mode) and not path.is_symlink() and
                len(rows) < MAX_ARTIFACT_MEMBERS and info.st_size <= MAX_FILE_BYTES and
                total + info.st_size <= MAX_ARTIFACT_BYTES, "SAFE_CLOSED_DISPATCH_ARTIFACT")
        raw = owner.read(path)
        rows.append({"path": name, "bytes": len(raw), "sha256": sha(raw)})
        total += len(raw)
    authority = {key: report[key] for key in
                 ("runId", "runAttempt", "controllerSha", "source", "sourceTree", "sourceRef", "targetWorkflow")}
    manifest_pin = owned.original(owner.out/"artifact-manifest.original.json", {
        "schema": "cherri-final-ci-dispatch-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "credentialOrEnvironmentOrGitConfigRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-final-ci-dispatch-summary/1", **authority,
        "status": report["status"], "result": result_pin, "manifest": manifest_pin,
        "dispatchAccepted": report["dispatchAccepted"], "dispatchedRun": report["dispatchedRun"],
        "actualRunIdentityRequiresRootObservation": True, "ciPassed": False,
        "goExecutedByTransport": False, "nativeAcceptance": False, "formalAcceptance": False})
    owner.budget.check()


def main():
    require(len(sys.argv) == 1, "FIXED_DISPATCH_ENTRYPOINT")
    validate_bindings()
    os.umask(0o077)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=CLOSING_RESERVE_SECONDS) as budget:
        ctx = context(budget)
        out = ctx["output"]
        token = os.environ.pop(TOKEN_VARIABLE, None)
        owner = DispatchOwner(ctx["producer"], out, budget)
        owner.api_rows = []
        owner.signing_authority = {}
        owner.post_invocations = 0
        owner.dispatch_ready = False
        owner.run_discovery = None
        failures = []
        before_source = before_controller = after_source = after_controller = None
        source_ref_before = source_ref_after = None
        dispatch_status = None
        dispatch_accepted = False
        dispatched_run = None
        workflow_id = None
        owned.original(out/"event.original.json", ctx["eventRaw"])
        owned.original(out/"owner.original.py", owner.read(P/"dispatch.py"))
        owned.original(out/"helper.original.py", helper_bytes)
        owned.original(out/"controller-workflow.original.yml", owner.read(ctx["controller"]/WORKFLOW))
        owned.original(out/"invocation.original.json", {
            "schema": "cherri-final-ci-dispatch-invocation/1",
            "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
            "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceRef": SOURCE_BRANCH,
            "sourceParents": SOURCE_PARENTS, "sourceFiles": SOURCE_FILE_COUNT,
            "sourceRole": "FINAL_IMPLEMENTATION", "targetWorkflow": TARGET_WORKFLOW,
            "targetWorkflowSHA256": TARGET_WORKFLOW_SHA256,
            "workflowRef": ctx["workflowRef"], "workflowSha": ctx["workflowSha"],
            "wholeSeconds": WHOLE_SECONDS, "metadataSeconds": METADATA_SECONDS,
            "httpGetSeconds": GET_SECONDS, "httpPostSeconds": POST_SECONDS,
            "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
            "apiVersion": API_VERSION, "returnRunDetailsParameterSent": False, "maximumPostInvocations": 1,
            "postDispatchRunDiscovery": RUN_DISCOVERY_PROFILE,
            "credentialScope": "repository-managed GITHUB_TOKEN; contents:read/actions:write",
            "credentialOrEnvironmentOrGitConfigurationArchived": False,
            "newTransportOnly": True, "originalCISuiteBudgetsChanged": False})
        try:
            require(type(token) is str and re.fullmatch(r"[\x21-\x7e]{20,4096}", token) is not None,
                    "SCOPED_EPHEMERAL_TOKEN_REQUIRED")
            owned.original(out/"http-owner.original.py", verify_child_binding(owner))
            owner.worktree = ctx["controller"]
            before_controller = owner.snapshot()
            owned.original(out/"controller-before.original.json", before_controller)
            require(before_controller["head"] == ctx["controllerSha"] and
                    before_controller["head"] != SOURCE and before_controller["status"] == "" and
                    len(before_controller["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT+4, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_FINAL_SOURCE_CONTROLLER_PARENT")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_DISPATCH_FILES")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and
                    len(before_source["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT, "EXACT_DETACHED_FINAL_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            target_workflow = owner.read(ctx["producer"]/TARGET_WORKFLOW)
            require(len(target_workflow) == TARGET_WORKFLOW_BYTES and sha(target_workflow) == TARGET_WORKFLOW_SHA256 and
                    before_source["trackedPhysicalInputs"][TARGET_WORKFLOW] ==
                    {"mode": "100644", "blob": TARGET_WORKFLOW_BLOB,
                     "bytes": TARGET_WORKFLOW_BYTES, "sha256": TARGET_WORKFLOW_SHA256}, "UNCHANGED_EXISTING_RUNTIME_POC")
            owned.original(out/"target-workflow.original.yml", target_workflow)
            status, raw = owner.api("source-ref", "source-ref-opening", token)
            source_ref_before = validate_ref(status, raw)
            status, raw = owner.api("source-commit", "source-commit", token)
            require(status == 200, "COMMIT_HTTP200")
            commit = strict_json(raw)
            require(commit["sha"] == SOURCE and commit["tree"]["sha"] == SOURCE_TREE and
                    [x["sha"] for x in commit["parents"]] == SOURCE_PARENTS, "FINAL_COMMIT_TREE_PARENTS")
            status, raw = owner.api("workflow-file", "target-workflow-bytes", token)
            require(status == 200, "WORKFLOW_FILE_HTTP200")
            content = strict_json(raw)
            require(content["type"] == "file" and content["path"] == TARGET_WORKFLOW and
                    content["sha"] == TARGET_WORKFLOW_BLOB and content["size"] == TARGET_WORKFLOW_BYTES and
                    content["encoding"] == "base64", "EXACT_PROVIDER_WORKFLOW_FILE")
            require(base64.b64decode("".join(content["content"].split()), validate=True) == target_workflow,
                    "PROVIDER_AND_PHYSICAL_WORKFLOW_IDENTICAL")
            status, raw = owner.api("workflow-info", "registered-workflow", token)
            require(status == 200, "REGISTERED_WORKFLOW_HTTP200")
            workflow = strict_json(raw)
            workflow_id = workflow["id"]
            require(type(workflow_id) is int and 0 < workflow_id < 2**63 and
                    workflow["path"] == TARGET_WORKFLOW and workflow["name"] == "iOS 27 Shortcuts Runtime PoC" and
                    workflow["state"] == "active" and workflow["url"] ==
                    "https://api.github.com"+API_PREFIX+"/actions/workflows/"+str(workflow_id),
                    "EXACT_ACTIVE_EXISTING_WORKFLOW")
            handoff, request, request_raw = reviewed_signing_authority(owner, ctx, workflow_id)
            status, raw = owner.api("branch-runs", "branch-runs-before-post", token)
            retain_signing_original(owner, "pre-dispatch-runs", raw)
            before_runs = signing_run_list(status, raw)
            require(all(row["workflow_id"] != workflow_id for row in before_runs),
                    "NO_PREEXISTING_RUNTIME_POC_RUN_ON_FINAL_REF")
            prior_ids = [row["id"] for row in before_runs]
            status, raw = owner.api("source-ref", "source-ref-immediately-before-post", token)
            validate_ref(status, raw)
            intent = {
                "sourceCommit": SOURCE, "workflowId": workflow_id, "case": "ios27-runtime-poc",
                "ref": SOURCE_BRANCH, "onePostOnly": True, "priorRunIds": prior_ids,
                "beforePostUtc": utc_now(),
            }
            require(utc_value(handoff["recordedUTC"]) <= utc_value(intent["beforePostUtc"]),
                    "REVIEW_BEFORE_ACTUAL_POST_INTENT")
            retain_signing_original(owner, "intent", intent)
            owner.dispatch_ready = True
            dispatch_status, dispatch_response = owner.api("dispatch", "single-workflow-dispatch", token)
            dispatch_returned_monotonic = time.monotonic()
            dispatch_accepted = dispatch_status == 204 and dispatch_response == b""
            dispatch_result = {
                "postCount": owner.post_invocations, "returncode": owner.rows[-1]["exitCode"],
                "accepted204": dispatch_accepted, "recordedUtc": utc_now(),
                "actualHttpStatus": dispatch_status, "apiVersion": API_VERSION,
                "responseBytes": len(dispatch_response), "responseSHA256": sha(dispatch_response),
                "retryExecuted": False,
            }
            retain_signing_original(owner, "result", dispatch_result)
            require(dispatch_accepted, "ACTUAL_EMPTY_HTTP204_REQUIRED")
            dispatched_run = discover_runtime_run(owner, token, prior_ids, workflow_id,
                                                    request_raw, intent, dispatch_result,
                                                    dispatch_returned_monotonic)
            require(set(owner.signing_authority) == set(SIGNING_ORIGINAL_ROLES),
                    "COMPLETE_EIGHT_ORIGINAL_SIGNING_AUTHORITY")
            # This new transport preserves the original CI04 actual-204 contract.
            # An unresolved post-list is retained without another POST or an invented run.
        except BaseException as error:
            failures.append({"stage": "dispatch", "type": type(error).__name__,
                             "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
        finally:
            with budget.finalizing():
                try:
                    if source_ref_before is not None and type(token) is str:
                        status, raw = owner.api("source-ref", "source-ref-closing", token, finalizing=True)
                        source_ref_after = validate_ref(status, raw)
                except BaseException as error:
                    failures.append({"stage": "ref-closure", "type": type(error).__name__,
                                     "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out/"source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source, "FINAL_SOURCE_UNCHANGED")
                    owner.worktree = ctx["controller"]
                    after_controller = owner.snapshot(finalizing=True)
                    owned.original(out/"controller-after.original.json", after_controller)
                    require(before_controller is not None and after_controller == before_controller,
                            "DISPATCH_CONTROLLER_UNCHANGED")
                except BaseException as error:
                    failures.append({"stage": "source-closure", "type": type(error).__name__,
                                     "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
                token = None
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                closed = (not failures and owner.post_invocations == 1 and dispatch_accepted and
                          dispatched_run is not None and
                          set(owner.signing_authority) == set(SIGNING_ORIGINAL_ROLES) and
                          source_ref_before is not None and source_ref_after is not None)
                status = "PASS_RUNTIME204_DISPATCH_ACCEPTED_RUN_ID" if closed else "FAIL"
                report = {
                    "schema": "cherri-final-ci-dispatch/1", "status": status,
                    "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                    "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceRef": SOURCE_BRANCH,
                    "sourceRole": "FINAL_IMPLEMENTATION", "targetWorkflow": TARGET_WORKFLOW,
                    "targetWorkflowSHA256": TARGET_WORKFLOW_SHA256, "targetWorkflowId": workflow_id,
                    "dispatchedRun": dispatched_run, "postInvocations": owner.post_invocations,
                    "dispatchHttpStatus": dispatch_status, "dispatchAccepted": dispatch_accepted,
                    "dispatchOutcomeUnknown": owner.post_invocations == 1 and
                        (not dispatch_accepted or dispatched_run is None),
                    "signingAuthorityFormat": SIGNING_AUTHORITY_FORMAT,
                    "rootHandoffSchema": ROOT_HANDOFF_SCHEMA, "rootPlanSchema": ROOT_PLAN_SCHEMA,
                    "rootHandoffSHA256": ROOT_HANDOFF_SHA256, "rootPlanSHA256": ROOT_PLAN_SHA256,
                    "signingAuthorityOriginals": owner.signing_authority,
                    "actualRunIdentityRequiresRootObservation": True,
                    "expectedActualRun": {"head_sha": SOURCE, "event": "workflow_dispatch",
                                          "path": TARGET_WORKFLOW, "workflow_id": workflow_id},
                    "sourceUnchanged": before_source is not None and before_source == after_source,
                    "controllerUnchanged": before_controller is not None and before_controller == after_controller,
                    "apiOriginals": owner.api_rows, "processes": owner.rows,
                    "runDiscovery": owner.run_discovery,
                    "wholeOwnerSeconds": WHOLE_SECONDS, "elapsedSeconds": time.monotonic()-budget.started,
                    "metadataSeconds": METADATA_SECONDS, "httpGetSeconds": GET_SECONDS, "httpPostSeconds": POST_SECONDS,
                    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
                    "failures": failures, "retryExecuted": False, "workflowOrSourceChanged": False,
                    "goExecutedByTransport": False, "nativeExecutedByTransport": False,
                    "ciPassed": False, "nativeAcceptance": False, "formalAcceptance": False,
                    "credentialOrEnvironmentOrGitConfigurationRetained": False}
                with budget.defer():
                    result_pin = owned.original(out/"result.original.json", report)
                seal(owner, report, result_pin)
        print(json.dumps({"result": str(out/"result.original.json"), **result_pin,
                          "status": report["status"], "dispatchedRun": dispatched_run}), flush=True)
        return 0 if report["status"] == "PASS_RUNTIME204_DISPATCH_ACCEPTED_RUN_ID" else 1


if __name__ == "__main__":
    raise SystemExit(main())
