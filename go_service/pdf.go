package main

import (
    "fmt"

    "github.com/unidoc/unipdf/v3/creator"
    "github.com/unidoc/unipdf/v3/model"
)

func GenerateStudentPDF(student Student, filePath string) error {
    c := creator.New()

    // Load built-in Helvetica font
    font, err := model.NewStandard14Font(model.HelveticaName)
    if err != nil {
        return err
    }

    // ========== Title ==========
    title := c.NewParagraph("Student Report")
    title.SetFont(font)
    title.SetFontSize(22)
    title.SetMargins(0, 0, 20, 15)
    c.Draw(title)

    // ========== Student Header ==========
    header := c.NewParagraph(fmt.Sprintf("Student: %s", student.Name))
    header.SetFont(font)
    header.SetFontSize(16)
    header.SetMargins(0, 0, 10, 10)
    c.Draw(header)

    // Helper function for rows
    addField := func(label, value string) {
        p := c.NewParagraph(fmt.Sprintf("%s: %s", label, value))
        p.SetFont(font)
        p.SetFontSize(12)
        p.SetLineHeight(1.3)
        p.SetMargins(0, 0, 4, 4)
        c.Draw(p)
    }

    // ========== Fields ==========
    addField("Email", student.Email)
    addField("System Access", fmt.Sprintf("%v", student.SystemAccess))
    addField("Phone", student.Phone)
    addField("Gender", student.Gender)
    addField("DOB", student.Dob) // <- corrected
    addField("Class", student.Class)
    addField("Section", student.Section)
    addField("Roll", fmt.Sprintf("%d", student.Roll)) // <- int → string
    addField("Father Name", student.FatherName)
    addField("Father Phone", student.FatherPhone)
    addField("Mother Name", student.MotherName)
    addField("Mother Phone", student.MotherPhone)
    addField("Guardian Name", student.GuardianName)
    addField("Guardian Phone", student.GuardianPhone)
    addField("Relation of Guardian", student.RelationOfGuardian)
    addField("Current Address", student.CurrentAddress)
    addField("Permanent Address", student.PermanentAddress)
    addField("Admission Date", student.AdmissionDate)
    addField("Reporter", student.ReporterName)

    // Save output
    return c.WriteToFile(filePath)
}
