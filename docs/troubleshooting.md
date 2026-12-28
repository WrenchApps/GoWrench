# Troubleshooting

## Cannot open the manifest

Run Docker from the repository root. Check that the file exists on the host and that the destination after the first path in `-v` matches `PATH_FILE_CONFIG`. Leave `PATH_FOLDER_CONFIG` unset when loading a single file.

## Connection refused or port already allocated

Check the container logs. If port 9090 is busy, change the mapping to `127.0.0.1:9091:9090` and request `http://127.0.0.1:9091/hello`. The container still listens on 9090.

## 404 or 405

Check the route for a 404 and the method for a 405. The tutorial uses `GET /hello`. The root path serves a separate diagnostic page.

## Unexpected body or missing header

Restart after editing the manifest. Match each ID exactly and use only one of `actionId` and `flowActionId`. In the [flow example](flow.md), the last mock controls the headers.

## 500 in contract maps

If you receive `Failed to apply math operations.`, check the numeric field used by `math` in each item. For example, `cost.total*2` requires a numeric value at `cost.total`. Missing, null or boolean values stop the map. For `Failed to format values.`, check the input date format.

The first error stops subsequent map operations with or without `sequence`. An invalid list item prevents a partial response. If the error occurred in `trigger.after`, the action has already run. Check the outcome upstream before retrying.

## 502 Bad Gateway

A refused connection or an interrupted HTTP response can produce a 502. If the destination received the request, it may have completed the operation before disconnecting. Check the outcome before retrying an irreversible operation. Complete HTTP responses keep their original status.
