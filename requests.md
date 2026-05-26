# Tally JSON Requests Documentation

This document contains all cURL requests (1–14) for fetching data from Tally using JSON-based API.

---

## 🔹 Common Configuration

* **Base URL:** `http://localhost:9000`
* **Method:** `POST`
* **Headers:**

  * `content-type: application/json`
  * `version: 1`
  * `tallyrequest: Export`
  * `type: Collection`

---

## 1. Groups JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Groups" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "NatureOfGroup",
          "IsRevenue",
          "AffectsGrossProfit"
        ]
      }
    }
  }'
```

---

## 2. Ledger JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Ledgers" \
  -d '{
    "header": {
      "version": 1,
      "tallyrequest": "Export",
      "type": "Collection",
      "id": "List of Ledgers"
    },
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "OpeningBalance",
          "ClosingBalance"
        ]
      }
    }
  }'
```

---

## 3. Vouchers JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Voucher Types" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "NumberingMethod",
          "IsDeemedPositive",
          "InAlterLocation",
          "MultipleNarration",
          "IsOptional",
          "CommonNarration",
          "PrintAfterSave",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 4. Cost Centres JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Cost Centres" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "Category",
          "RevenueItems",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 5. Cost Categories JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Cost Categories" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "AllocateRevenue",
          "AllocateNonRevenue",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 6. Stock Groups JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Stock Groups" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "IsAddable",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 7. Stock Items JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Stock Items" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "Category",
          "BaseUnits",
          "OpeningBalance",
          "OpeningRate",
          "OpeningValue",
          "ClosingBalance",
          "ClosingRate",
          "ClosingValue",
          "CostedOnAvg",
          "IsSimpleUnit",
          "HSNCode",
          "GSTApplicable",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 8. Stock Categories JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Stock Categories" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 9. Godowns JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Godowns" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "Address",
          "IsExternal",
          "IsInternal",
          "HasNoSpace",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 10. Budget JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Budgets" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "FromDate",
          "ToDate",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 11. Scenarios JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Scenarios" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "IncludeActuals",
          "IncludeZeroEntries",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 12. Employee Categories JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Employee Categories" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 13. Attendance / Production Types JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Attendance Types" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "AttendanceType",
          "PeriodType",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 14. Pay Heads JSON Request

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version": 1 \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: List of Pay Heads" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        },
        "fetchlist": [
          "Name",
          "Parent",
          "PayHeadType",
          "EffectiveDateOfPayHead",
          "CalculationType",
          "LeaveLedger",
          "MasterID"
        ]
      }
    }
  }'
```

---

## 15. Currencies Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: Currencies" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## 16. GST Classification Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: GSTClassification" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## 17. Unit Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: Unit" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## 18. Attendance Unit Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: AttendanceUnit" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## 19. TDS Rate Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: TDSRate" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## 20. Employee Category Collection

```bash
curl -X POST http://localhost:9000 \
  -H "content-type: application/json" \
  -H "version: 1" \
  -H "tallyrequest: Export" \
  -H "type: Collection" \
  -H "id: EmployeeCategory" \
  -d '{
    "body": {
      "desc": {
        "staticvariables": {
          "svcurrentcompany": "NPAV"
        }
      }
    }
  }'
```

---

## ✅ Notes

* Ensure Tally is running with HTTP enabled on port `9000`.
* These APIs are for **data export (read-only)**.

---
